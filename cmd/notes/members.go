package main

import (
	"database/sql"
	"net/http"
)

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

func addMember(tx *sql.Tx, r *http.Request, actor string) (reply, error) {
	team, target, err := membershipTarget(tx, r, actor)
	if err != nil {
		return reply{}, err
	}
	_, err = tx.ExecContext(r.Context(), "INSERT INTO memberships VALUES (?, ?, 0) ON CONFLICT DO NOTHING", team, target)
	return reply{status: http.StatusNoContent}, err
}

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
