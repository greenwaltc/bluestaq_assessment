package main

import (
	"encoding/json"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Note grants", func() {
	It("uses the strongest current grant without exposing its sources", func(ctx SpecContext) {
		f := freshAPI(ctx)
		alice, bob, devon := f.token("alice"), f.token("bob"), f.token("devon")
		n := "/notes/" + f.create(alice)
		Expect(f.request(alice, "PUT", n+"/grants/teams/green", `{"role":"editor"}`).code).To(Equal(403))
		Expect(f.request(alice, "PUT", n+"/grants/users/bob", `{"role":"viewer"}`).code).To(Equal(204))
		Expect(f.request(alice, "PUT", n+"/grants/users/devon", `{"role":"viewer"}`).code).To(Equal(204))
		Expect(f.request(devon, "GET", n, "").body).To(ContainSubstring(`"effectiveRole":"viewer"`))
		Expect(f.request(alice, "PUT", n+"/grants/teams/blue", `{"role":"viewer"}`).code).To(Equal(204))
		Expect(f.request(alice, "PUT", n+"/grants/teams/red", `{"role":"editor"}`).code).To(Equal(204))
		Expect(f.request(alice, "PUT", n+"/grants/teams/red", `{"role":"editor"}`).code).To(Equal(204))
		var grants []grant
		Expect(json.Unmarshal([]byte(f.request(alice, "GET", n+"/grants", "").body), &grants)).To(Succeed())
		Expect(grants).To(ConsistOf(
			grant{"users", "bob", "viewer"}, grant{"users", "devon", "viewer"},
			grant{"teams", "blue", "viewer"}, grant{"teams", "red", "editor"},
		))
		Expect(f.request(bob, "PUT", n, `{"title":"Bob","body":""}`).code).To(Equal(200))
		Expect(f.request(bob, "GET", n+"/grants", "").code).To(Equal(403))
		Expect(f.request(bob, "DELETE", n, "").code).To(Equal(403))
		Expect(f.request(bob, "GET", "/notes", "").body).To(MatchJSON(`[{"id":"` + n[len("/notes/"):] + `","ownerId":"alice","title":"Bob","body":"","effectiveRole":"editor"}]`))
		Expect(f.request(alice, "DELETE", n+"/grants/teams/red", "").code).To(Equal(204))
		Expect(f.request(bob, "PUT", n, `{"title":"Rejected","body":""}`).code).To(Equal(403))
		Expect(f.request(alice, "DELETE", n, "").code).To(Equal(204))
		var remaining int
		Expect(f.db.QueryRow("SELECT (SELECT count(*) FROM user_grants) + (SELECT count(*) FROM team_grants)").Scan(&remaining)).To(Succeed())
		Expect(remaining).To(BeZero())
	})
	It("lets the departed owner retain, reduce or revoke an existing team grant", func(ctx SpecContext) {
		f := freshAPI(ctx)
		alice := f.token("alice")
		n := "/notes/" + f.create(alice) + "/grants/teams/blue"
		Expect(f.request(alice, "PUT", n, `{"role":"editor"}`).code).To(Equal(204))
		_, err := f.db.Exec("DELETE FROM memberships WHERE user_id='alice' AND team_id='blue'")
		Expect(err).NotTo(HaveOccurred())
		Expect(f.request(alice, "PUT", n, `{"role":"editor"}`).code).To(Equal(204))
		Expect(f.request(alice, "PUT", n, `{"role":"viewer"}`).code).To(Equal(204))
		Expect(f.request(alice, "PUT", n, `{"role":"editor"}`).code).To(Equal(403))
		Expect(f.request(alice, "DELETE", n, "").code).To(Equal(204))
		Expect(f.request(alice, "PUT", n, `{"role":"viewer"}`).code).To(Equal(403))
	})
})
