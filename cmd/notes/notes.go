package main

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"net/http"
	"strings"
)

// role ranks effective note access in ascending order.
type role int

// These ranks are ordered by privilege. SQLite stores viewer and editor
// using the numeric values required by schemaV1.
const (
	// noAccess makes the note invisible to the caller.
	noAccess role = iota
	// viewer can read the note.
	viewer
	// editor can read the note and replace its content.
	editor
	// owner has full access, including grant management and deletion.
	owner
)

// name returns the JSON role name or an empty string for a role without
// a public representation.
func (r role) name() string {
	switch r {
	case owner:
		return "owner"
	case editor:
		return "editor"
	case viewer:
		return "viewer"
	default:
		return ""
	}
}

// note is the JSON view of a note as seen by the requesting user.
type note struct {
	// ID is the opaque server-assigned identifier.
	ID string `json:"id"`
	// OwnerID identifies the user with exclusive grant and deletion privileges.
	OwnerID string `json:"ownerId"`
	// Title contains at least one non-whitespace character.
	Title string `json:"title"`
	// Body is plain text and may be empty.
	Body string `json:"body"`
	// EffectiveRole is the requester's highest current role on this note.
	EffectiveRole string `json:"effectiveRole"`
}

// readNote scans the projection returned by visibleNotes from a row or row
// iterator. It returns both the note's JSON view and the comparable access
// rank for authorization.
func readNote(row interface{ Scan(...any) error }) (note, role, error) {
	var n note
	var access role
	err := row.Scan(&n.ID, &n.OwnerID, &n.Title, &n.Body, &access)
	n.EffectiveRole = access.name()
	return n, access, err
}

// requireNote loads the note named by the id path value and enforces minimum.
// A missing or invisible note returns 404. A visible note with insufficient
// access returns 403.
func requireNote(tx *sql.Tx, r *http.Request, actor string, minimum role) (note, error) {
	id := r.PathValue("id")
	n, access, err := readNote(tx.QueryRowContext(r.Context(), visibleNotes+" WHERE id = ?2", actor, id))
	if errors.Is(err, sql.ErrNoRows) {
		return note{}, notFound
	}
	if err != nil {
		return note{}, err
	}
	if access < minimum {
		return note{}, forbidden
	}
	return n, nil
}

// visibleNotes selects the notes readable by the user ID bound to ?1.
// It gives the owner full access and otherwise takes the maximum of the
// direct grant and grants through current team memberships.
const visibleNotes = `
WITH access AS (
	SELECT id, owner_id, title, body,
		CASE WHEN owner_id = ?1 THEN 3 ELSE MAX(
			COALESCE((SELECT role FROM user_grants WHERE note_id = notes.id AND user_id = ?1), 0),
			COALESCE((SELECT MAX(g.role) FROM team_grants AS g
				JOIN memberships AS m ON m.team_id = g.team_id
				WHERE g.note_id = notes.id AND m.user_id = ?1), 0)
		) END AS role
	FROM notes
)
SELECT id, owner_id, title, body, role
FROM (SELECT * FROM access WHERE role > 0)
`

// createNote handles POST /notes. It requires a nonblank title and accepts
// an optional plain-text body, which defaults to empty. It returns 201 with
// the new private note and assigns ownership to actor.
func createNote(tx *sql.Tx, r *http.Request, actor string) (reply, error) {
	fields, err := readStrings(r, []string{"title"}, "body")
	if err != nil {
		return reply{}, err
	}
	if strings.TrimSpace(fields["title"]) == "" {
		return reply{}, badRequest
	}
	n := note{ID: rand.Text(), OwnerID: actor, Title: fields["title"], Body: fields["body"], EffectiveRole: owner.name()}
	_, err = tx.ExecContext(r.Context(), "INSERT INTO notes (id,owner_id,title,body) VALUES (?, ?, ?, ?)", n.ID, n.OwnerID, n.Title, n.Body)
	return reply{http.StatusCreated, n}, err
}

// listNotes handles GET /notes. It returns 200 with the notes actor can
// currently read, in unspecified order. With no visible notes it returns
// an empty JSON array.
func listNotes(tx *sql.Tx, r *http.Request, actor string) (reply, error) {
	rows, err := tx.QueryContext(r.Context(), visibleNotes, actor)
	if err != nil {
		return reply{}, err
	}
	defer rows.Close()
	notes := []note{}
	for rows.Next() {
		n, _, err := readNote(rows)
		if err != nil {
			return reply{}, err
		}
		notes = append(notes, n)
	}
	return reply{http.StatusOK, notes}, rows.Err()
}

// getNote handles GET /notes/{id}. It requires viewer access or higher and
// returns 200 with the note and actor's effective role.
func getNote(tx *sql.Tx, r *http.Request, actor string) (reply, error) {
	n, err := requireNote(tx, r, actor, viewer)
	return reply{http.StatusOK, n}, err
}

// replaceNote handles PUT /notes/{id}. It requires editor access or higher
// before validating the required title and body strings. The title must
// be nonblank. The last committed replacement wins. It returns 200 with
// the updated note.
func replaceNote(tx *sql.Tx, r *http.Request, actor string) (reply, error) {
	n, err := requireNote(tx, r, actor, editor)
	if err != nil {
		return reply{}, err
	}
	fields, err := readStrings(r, []string{"title", "body"})
	if err != nil {
		return reply{}, err
	}
	if strings.TrimSpace(fields["title"]) == "" {
		return reply{}, badRequest
	}
	n.Title, n.Body = fields["title"], fields["body"]
	_, err = tx.ExecContext(r.Context(), "UPDATE notes SET title = ?, body = ? WHERE id = ?", n.Title, n.Body, n.ID)
	return reply{http.StatusOK, n}, err
}

// deleteNote handles DELETE /notes/{id}. Only the owner can permanently
// delete the note and its grants. Success returns 204.
func deleteNote(tx *sql.Tx, r *http.Request, actor string) (reply, error) {
	n, err := requireNote(tx, r, actor, owner)
	if err != nil {
		return reply{}, err
	}
	_, err = tx.ExecContext(r.Context(), "DELETE FROM notes WHERE id = ?", n.ID)
	return reply{status: http.StatusNoContent}, err
}
