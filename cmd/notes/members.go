package main

import (
	"database/sql"
	"net/http"
)

// membershipTarget validates the teamId and userId path values for a
// bodyless membership request. An unknown team returns 404. On a known
// team, a non-admin gets 403 before the target user is checked. An
// unknown target returns 404 and a nonempty or unknown body length
// returns 400.
func membershipTarget(tx *sql.Tx, r *http.Request, actor string) (string, string, error) {
	team, target := r.PathValue("teamId"), r.PathValue("userId")
	var knownTeam, admin bool
	err := tx.QueryRowContext(r.Context(), `
		SELECT EXISTS (SELECT 1 FROM teams WHERE id = ?1),
			EXISTS (SELECT 1 FROM memberships WHERE team_id = ?1 AND user_id = ?2 AND is_admin = 1)
	`, team, actor).Scan(&knownTeam, &admin)
	if err != nil {
		return "", "", err
	}
	if !knownTeam {
		return "", "", notFound
	}
	if !admin {
		return "", "", forbidden
	}
	knownUser, err := userExists(tx, r, target)
	if err != nil {
		return "", "", err
	}
	if !knownUser {
		return "", "", notFound
	}
	if r.ContentLength != 0 {
		return "", "", badRequest
	}
	return team, target, nil
}

// addMember handles PUT /teams/{teamId}/members/{userId}. A team admin
// can add a known user as an ordinary member. It returns 204 and preserves
// any existing membership, including an admin role. Team grants apply to
// the added member on subsequent requests.
func addMember(tx *sql.Tx, r *http.Request, actor string) (reply, error) {
	team, target, err := membershipTarget(tx, r, actor)
	if err != nil {
		return reply{}, err
	}
	_, err = tx.ExecContext(r.Context(), "INSERT INTO memberships VALUES (?, ?, 0) ON CONFLICT DO NOTHING", team, target)
	return reply{status: http.StatusNoContent}, err
}

// removeMember handles DELETE /teams/{teamId}/members/{userId}. A team
// admin can remove an ordinary membership. Admin memberships, including
// the caller's own, return 403. A known user whose ordinary membership
// is already absent still returns 204. Direct grants and grants through
// other teams continue to apply.
func removeMember(tx *sql.Tx, r *http.Request, actor string) (reply, error) {
	team, target, err := membershipTarget(tx, r, actor)
	if err != nil {
		return reply{}, err
	}
	var admin bool
	err = tx.QueryRowContext(r.Context(), `
		SELECT EXISTS (SELECT 1 FROM memberships WHERE team_id = ? AND user_id = ? AND is_admin = 1)
	`, team, target).Scan(&admin)
	if err != nil {
		return reply{}, err
	}
	if admin {
		return reply{}, forbidden
	}
	_, err = tx.ExecContext(r.Context(), "DELETE FROM memberships WHERE team_id = ? AND user_id = ?", team, target)
	return reply{status: http.StatusNoContent}, err
}
