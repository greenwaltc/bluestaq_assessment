package main

import (
	"context"
	"database/sql"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("SQLite initialization", func() {
	It("persists roster changes and enforces foreign keys on reopen", func(ctx SpecContext) {
		dir := GinkgoT().TempDir()
		db, err := openDatabase(ctx, dir)
		Expect(err).NotTo(HaveOccurred())
		_, err = db.ExecContext(ctx, "DELETE FROM memberships WHERE team_id = 'red' AND user_id = 'bob'")
		Expect(err).NotTo(HaveOccurred())
		Expect(db.Close()).To(Succeed())

		for range 2 {
			db, err = openDatabase(ctx, dir)
			Expect(err).NotTo(HaveOccurred())
			var count int
			Expect(db.QueryRowContext(ctx, "SELECT count(*) FROM memberships WHERE team_id = 'red' AND user_id = 'bob'").Scan(&count)).To(Succeed())
			Expect(count).To(BeZero())
			_, err = db.ExecContext(ctx, "INSERT INTO memberships VALUES ('red','unknown',0)")
			Expect(err).To(HaveOccurred())
			Expect(db.Close()).To(Succeed())
		}
	})
	It("rolls back incomplete migrations", func() {
		db, err := sql.Open("sqlite", ":memory:")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(db.Close)
		_, err = db.Exec("CREATE TABLE teams (id TEXT PRIMARY KEY)")
		Expect(err).NotTo(HaveOccurred())
		Expect(migrate(context.Background(), db)).NotTo(Succeed())
		var count int
		Expect(db.QueryRow("SELECT count(*) FROM sqlite_schema WHERE name='users'").Scan(&count)).To(Succeed())
		Expect(count).To(BeZero())
	})
})
