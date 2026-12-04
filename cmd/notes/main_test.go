package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestNotes(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Team Notes bootstrap")
}

var _ = Describe("Service health", func() {
	It("returns the startup probe contract", Label("unit"), func() {
		response := httptest.NewRecorder()
		routes().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))
		Expect(response.Code).To(Equal(http.StatusOK))
		Expect(response.Header().Get("Content-Type")).To(Equal("application/json"))
		Expect(response.Body.String()).To(MatchJSON(`{"status":"ok"}`))
	})

	It("serves the probe over a loopback HTTP connection", Label("integration"), func() {
		server := httptest.NewServer(routes())
		DeferCleanup(server.Close)
		response, err := server.Client().Get(server.URL + "/healthz")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(response.Body.Close)
		body, err := io.ReadAll(response.Body)
		Expect(err).NotTo(HaveOccurred())
		Expect(response.StatusCode).To(Equal(http.StatusOK))
		Expect(body).To(MatchJSON(`{"status":"ok"}`))
	})

	DescribeTable("rejects requests outside the probe contract", Label("regression"),
		func(method, path string, status int) {
			response := httptest.NewRecorder()
			routes().ServeHTTP(response, httptest.NewRequest(method, path, nil))
			Expect(response.Code).To(Equal(status))
		},
		Entry("unknown subpath", http.MethodGet, "/healthz/missing", http.StatusNotFound),
		Entry("unsupported method", http.MethodPost, "/healthz", http.StatusMethodNotAllowed),
	)
})
