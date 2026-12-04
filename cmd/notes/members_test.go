package main

import (
	"sync"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Membership changes", func() {
	It("enforces the addressed team's admin and reassesses an existing token after removal", func(ctx SpecContext) {
		f := freshAPI(ctx)
		alice, bob, casey := f.token("alice"), f.token("bob"), f.token("casey")
		id := "/notes/" + f.create(alice)
		bobRed := "/teams/red/members/bob"
		Expect(f.request(alice, "PUT", id+"/grants/teams/red", `{"role":"editor"}`).code).To(Equal(204))
		Expect(f.request(alice, "PUT", id+"/grants/users/bob", `{"role":"viewer"}`).code).To(Equal(204))
		Expect(f.request(bob, "DELETE", bobRed, "").code).To(Equal(403))
		Expect(f.request(casey, "DELETE", "/teams/red/members/casey", "").code).To(Equal(403))
		_, err := f.db.Exec("INSERT INTO memberships VALUES ('green','devon',1)")
		Expect(err).NotTo(HaveOccurred())
		Expect(f.request(f.token("devon"), "DELETE", bobRed, "").code).To(Equal(403))
		Expect(f.request(bob, "PUT", id, `{"title":"Before","body":"saved"}`).code).To(Equal(200))
		Expect(f.request(casey, "DELETE", bobRed, "").code).To(Equal(204))
		Expect(f.request(casey, "DELETE", bobRed, "").code).To(Equal(204))
		var wg sync.WaitGroup
		responses := make([]recorded, 8)
		for i := range responses {
			wg.Go(func() {
				if i%2 == 0 {
					responses[i] = f.request(bob, "PUT", id, `{"title":"Denied","body":"denied"}`)
				} else {
					responses[i] = f.request(alice, "GET", id, "")
				}
			})
		}
		wg.Wait()
		for i, response := range responses {
			if i%2 == 0 {
				Expect(response.code).To(Equal(403))
			} else {
				Expect(response.body).To(ContainSubstring(`"title":"Before"`))
				Expect(response.body).To(ContainSubstring(`"body":"saved"`))
			}
		}
		Expect(f.request(bob, "GET", id, "").body).To(ContainSubstring(`"effectiveRole":"viewer"`))
		Expect(f.request(casey, "PUT", bobRed, "").code).To(Equal(204))
		Expect(f.request(bob, "GET", id, "").body).To(ContainSubstring(`"effectiveRole":"editor"`))
	})
})
