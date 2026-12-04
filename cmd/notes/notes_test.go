package main

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Private note operations", func() {
	It("validates creates and full replacements and keeps other callers isolated", func(ctx SpecContext) {
		f := freshAPI(ctx)
		alice, bob := f.token("alice"), f.token("bob")
		Expect(f.request("", "GET", "/notes", "").code).To(Equal(401))
		Expect(f.request(alice, "POST", "/notes", `{"title":" \t"}`).code).To(Equal(400))
		Expect(f.request(alice, "POST", "/notes", `{"title":"Checklist","ownerId":"bob"}`).code).To(Equal(400))
		id := f.create(alice)
		path := "/notes/" + id
		Expect(f.request(bob, "GET", "/notes", "").body).To(MatchJSON("[]"))
		missing := f.request(bob, "GET", "/notes/unknown", "")
		Expect(missing.code).To(Equal(404))
		Expect(f.request(bob, "GET", path, "")).To(Equal(missing))
		Expect(f.request(bob, "PUT", path, `{"title":null}`)).To(Equal(missing))
		Expect(f.request(alice, "PUT", path, `{"title":"Incomplete"}`).code).To(Equal(400))
		Expect(f.request(alice, "PUT", path, `{"title":"Incomplete","body":null}`).code).To(Equal(400))
		Expect(f.request(alice, "GET", path, "").body).To(ContainSubstring(`"title":"Checklist"`))
		Expect(f.request(alice, "PUT", path, `{"title":"First","body":"first"}`).code).To(Equal(200))
		Expect(f.request(alice, "PUT", path, `{"title":"Last","body":""}`).code).To(Equal(200))
		Expect(f.request(alice, "GET", path, "").body).To(MatchJSON(`{"id":"` + id + `","ownerId":"alice","title":"Last","body":"","effectiveRole":"owner"}`))
		Expect(f.request(alice, "DELETE", path, "")).To(Equal(recorded{code: 204}))
		Expect(f.request(alice, "PUT", path, `{"title":"Last","body":""}`)).To(Equal(missing))
	})
})

func freshAPI(ctx SpecContext) apiFixture {
	issue, verify, err := localTokens()
	Expect(err).NotTo(HaveOccurred())
	return newAPIFixture(ctx, issue, verify)
}

func (f apiFixture) create(token string) string {
	r := f.request(token, "POST", "/notes", `{"title":"Checklist"}`)
	Expect(r.code).To(Equal(201))
	var created note
	Expect(json.Unmarshal([]byte(r.body), &created)).To(Succeed())
	Expect(created.ID).NotTo(BeEmpty())
	Expect(created.Body).To(BeEmpty())
	Expect(created.EffectiveRole).To(Equal("owner"))
	return created.ID
}
