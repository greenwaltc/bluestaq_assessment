// Notes runs the Team Notes REST API over local HTTPS. Users own plain-text
// notes and can grant viewer or editor access to individual users and teams.
//
// # Run and connect
//
// From the repository root, run ./task dev:cold-start and wait for the
// service.listening log event. The default address is https://127.0.0.1:8080.
// NOTES_ADDR selects a loopback host and port. NOTES_DATA_DIR sets the
// data directory, which defaults to .local/team-notes. Trust tls/ca.pem
// from that directory when connecting.
//
//	curl --cacert .local/team-notes/tls/ca.pem https://127.0.0.1:8080/healthz
//
// GET /healthz returns HTTP 200 with {"status":"ok"}. POST /dev/tokens with
// Content-Type: application/json and a body such as {"userId":"alice"}
// returns a short-lived accessToken.
// Send it in the Authorization header as Bearer <accessToken> on subsequent
// requests. The demo issuer accepts seeded user IDs without credentials.
// SQLite data and the development CA survive a restart. Request new tokens
// after restarting the service.
//
// # API guide
//
//   - Notes. POST and GET /notes create and list notes. GET, PUT, and
//     DELETE /notes/{id} read, replace, and permanently delete a note.
//   - Sharing. GET /notes/{id}/grants lists explicit grants. PUT and
//     DELETE /notes/{id}/grants/{type}/{recipientId} set and revoke one
//     grant. The recipient type is users or teams.
//   - Teams. PUT and DELETE /teams/{teamId}/members/{userId} add and
//     remove ordinary members. The seeded admins manage their own teams.
//
// A new note is private. The strongest direct or current team grant applies
// on each request. Viewers can read and editors can replace content. Only
// the owner can delete a note or manage its grants. The owner must belong to
// a team to create or raise its grant. Membership changes take effect on the
// next request, including when a client reuses a valid token.
//
// Protected routes return 401 when bearer authentication fails. A note
// hidden from the caller returns the same 404 as an unknown note ID.
// A caller who can see the note receives 403 when their role is insufficient.
//
// # Follow a request
//
// Start with apiRoutes in the declaration index. The endpoint.run method
// authenticates the caller, opens a request-scoped SQLite transaction, and
// commits before a success response is sent. requireNote applies the role
// from visibleNotes in that same transaction. Run ./task dev:docs to browse
// the reference, or use go doc -all -u -cmd ./cmd/notes in the terminal.
// The repository's openapi.yaml contains the full wire contract and examples.
package main
