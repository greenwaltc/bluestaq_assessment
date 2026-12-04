package main

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"net/http"
	"strings"
)

type role int

const (
	noAccess role = iota
	viewer
	editor
	owner
)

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

type note struct {
	ID            string `json:"id"`
	OwnerID       string `json:"ownerId"`
	Title         string `json:"title"`
	Body          string `json:"body"`
	EffectiveRole string `json:"effectiveRole"`
}

func readNote(row interface{ Scan(...any) error }) (note, role, error) {
	var n note
	var access role
	err := row.Scan(&n.ID, &n.OwnerID, &n.Title, &n.Body, &access)
	n.EffectiveRole = access.name()
	return n, access, err
}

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

func getNote(tx *sql.Tx, r *http.Request, actor string) (reply, error) {
	n, err := requireNote(tx, r, actor, viewer)
	return reply{http.StatusOK, n}, err
}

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

func deleteNote(tx *sql.Tx, r *http.Request, actor string) (reply, error) {
	n, err := requireNote(tx, r, actor, owner)
	if err != nil {
		return reply{}, err
	}
	_, err = tx.ExecContext(r.Context(), "DELETE FROM notes WHERE id = ?", n.ID)
	return reply{status: http.StatusNoContent}, err
}
