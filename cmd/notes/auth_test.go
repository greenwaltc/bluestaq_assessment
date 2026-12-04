package main

import (
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Development bearer authentication", func() {
	It("issues a verified subject and checks issuer, audience, expiry and signature before handling a request", func(ctx SpecContext) {
		key := []byte("test-only-32-byte-signing-secret!")
		issue, verify := tokenFunctions(key)
		f := newAPIFixture(ctx, issue, verify)
		f.mux.HandleFunc("GET /protected-test", (endpoint{db: f.db, logger: f.logger, verify: verify}).handle(
			func(_ *sql.Tx, _ *http.Request, actor string) (reply, error) {
				return reply{status: 200, body: map[string]string{"actor": actor}}, nil
			}, true))
		Expect(f.request("", "POST", "/dev/tokens", `{"userId":"unknown"}`).code).To(Equal(404))
		Expect(f.request("", "POST", "/dev/tokens", `{"userId":null}`).code).To(Equal(400))
		bearer := f.token("alice")
		Expect(f.request(bearer, "GET", "/protected-test", "").body).To(MatchJSON(`{"actor":"alice"}`))
		Expect(f.request("", "GET", "/protected-test", "").challenge).To(Equal("Bearer"))
		now := time.Now()
		for _, tc := range []struct {
			issuer, audience, subject string
			expiry                    time.Time
			key                       []byte
		}{
			{tokenIssuer, tokenAudience, "alice", now.Add(-time.Minute), key},
			{"wrong", tokenAudience, "alice", now.Add(time.Minute), key},
			{tokenIssuer, "wrong", "alice", now.Add(time.Minute), key},
			{tokenIssuer, tokenAudience, "alice", now.Add(time.Minute), []byte("different-test-signing-key")},
			{tokenIssuer, tokenAudience, "unknown", now.Add(time.Minute), key},
		} {
			signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
				Issuer: tc.issuer, Audience: jwt.ClaimStrings{tc.audience}, Subject: tc.subject, ExpiresAt: jwt.NewNumericDate(tc.expiry),
			}).SignedString(tc.key)
			Expect(err).NotTo(HaveOccurred())
			res := f.request(signed, "GET", "/protected-test", "")
			Expect(res.code).To(Equal(401))
			Expect(res.challenge).To(Equal("Bearer"))
		}
	})
})

type apiFixture struct {
	db     *sql.DB
	mux    *http.ServeMux
	logger *slog.Logger
}

type recorded struct {
	code      int
	body      string
	challenge string
}

func newAPIFixture(ctx SpecContext, issue, verify func(string) (string, error)) apiFixture {
	db, err := openDatabase(ctx, GinkgoT().TempDir())
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(db.Close)
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	return apiFixture{db: db, mux: apiRoutes(db, logger, issue, verify), logger: logger}
}

func (f apiFixture) request(token, method, path, data string) recorded {
	r := httptest.NewRequest(method, path, strings.NewReader(data))
	if data != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	f.mux.ServeHTTP(w, r)
	return recorded{w.Code, w.Body.String(), w.Header().Get("WWW-Authenticate")}
}

func (f apiFixture) token(user string) string {
	res := f.request("", "POST", "/dev/tokens", `{"userId":"`+user+`"}`)
	Expect(res.code).To(Equal(200))
	var data struct{ AccessToken string }
	Expect(json.Unmarshal([]byte(res.body), &data)).To(Succeed())
	Expect(data.AccessToken).NotTo(BeEmpty())
	return data.AccessToken
}
