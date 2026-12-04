package main

import (
	"database/sql"
	"net/http"
)

// grant is the JSON view of one explicit note permission.
type grant struct {
	// Type selects the recipient namespace, users or teams.
	Type string `json:"type"`
	// RecipientID identifies the user or team within Type.
	RecipientID string `json:"recipientId"`
	// Role is the explicitly granted viewer or editor role.
	Role string `json:"role"`
}

// listGrants handles GET /notes/{id}/grants. It returns 200 with the
// explicit grants in unspecified order. Only the owner can list them.
// An unshared note returns an empty JSON array.
func listGrants(tx *sql.Tx, r *http.Request, actor string) (reply, error) {
	n, err := requireNote(tx, r, actor, owner)
	if err != nil {
		return reply{}, err
	}
	rows, err := tx.QueryContext(r.Context(), `
		SELECT 'users', user_id, role FROM user_grants WHERE note_id = ?1
		UNION ALL
		SELECT 'teams', team_id, role FROM team_grants WHERE note_id = ?1
	`, n.ID)
	if err != nil {
		return reply{}, err
	}
	defer rows.Close()
	grants := []grant{}
	for rows.Next() {
		var entry grant
		var value role
		if err := rows.Scan(&entry.Type, &entry.RecipientID, &value); err != nil {
			return reply{}, err
		}
		entry.Role = value.name()
		grants = append(grants, entry)
	}
	return reply{http.StatusOK, grants}, rows.Err()
}

// checkRecipient resolves type and recipientId from the request path.
// Only users and teams are valid types. An invalid type returns 400 and
// an unknown user or team returns 404. Check note ownership first.
func checkRecipient(tx *sql.Tx, r *http.Request) (string, string, error) {
	kind, id := r.PathValue("type"), r.PathValue("recipientId")
	var exists bool
	var err error
	switch kind {
	case "users":
		exists, err = userExists(tx, r, id)
	case "teams":
		err = tx.QueryRowContext(r.Context(), "SELECT EXISTS (SELECT 1 FROM teams WHERE id = ?)", id).Scan(&exists)
	default:
		return "", "", badRequest
	}
	if err != nil {
		return "", "", err
	}
	if !exists {
		return "", "", notFound
	}
	return kind, id, nil
}

// setGrant handles PUT /notes/{id}/grants/{type}/{recipientId}. Only the
// owner can set viewer or editor for a known user or team. Creating or
// increasing a team grant requires current membership in that team. A
// former member can still preserve or reduce the existing team grant.
// Repeating the same grant returns 204, as does any successful change.
func setGrant(tx *sql.Tx, r *http.Request, actor string) (reply, error) {
	n, err := requireNote(tx, r, actor, owner)
	if err != nil {
		return reply{}, err
	}
	kind, id, err := checkRecipient(tx, r)
	if err != nil {
		return reply{}, err
	}
	fields, err := readStrings(r, []string{"role"})
	if err != nil {
		return reply{}, err
	}
	var desired role
	switch fields["role"] {
	case "viewer":
		desired = viewer
	case "editor":
		desired = editor
	default:
		return reply{}, badRequest
	}
	if kind == "users" {
		_, err = tx.ExecContext(r.Context(), `
			INSERT INTO user_grants VALUES (?, ?, ?)
			ON CONFLICT (note_id, user_id) DO UPDATE SET role = excluded.role
		`, n.ID, id, desired)
		return reply{status: http.StatusNoContent}, err
	}
	var member bool
	var current role
	err = tx.QueryRowContext(r.Context(), `
		SELECT EXISTS (SELECT 1 FROM memberships WHERE team_id = ?2 AND user_id = ?3),
			COALESCE((SELECT role FROM team_grants WHERE note_id = ?1 AND team_id = ?2),0)
	`, n.ID, id, actor).Scan(&member, &current)
	if err != nil {
		return reply{}, err
	}
	if !member && desired > current {
		return reply{}, forbidden
	}
	_, err = tx.ExecContext(r.Context(), `
		INSERT INTO team_grants VALUES (?, ?, ?)
		ON CONFLICT (note_id, team_id) DO UPDATE SET role = excluded.role
	`, n.ID, id, desired)
	return reply{status: http.StatusNoContent}, err
}

// revokeGrant handles DELETE /notes/{id}/grants/{type}/{recipientId}. The
// owner can remove a direct or team grant, including after leaving that
// team. It returns 204 if a known recipient's grant is already absent.
// Independent grants still contribute to effective access.
func revokeGrant(tx *sql.Tx, r *http.Request, actor string) (reply, error) {
	n, err := requireNote(tx, r, actor, owner)
	if err != nil {
		return reply{}, err
	}
	kind, id, err := checkRecipient(tx, r)
	if err != nil {
		return reply{}, err
	}
	if kind == "users" {
		_, err = tx.ExecContext(r.Context(), "DELETE FROM user_grants WHERE note_id = ? AND user_id = ?", n.ID, id)
	} else {
		_, err = tx.ExecContext(r.Context(), "DELETE FROM team_grants WHERE note_id = ? AND team_id = ?", n.ID, id)
	}
	return reply{status: http.StatusNoContent}, err
}
