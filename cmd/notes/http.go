package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"slices"
	"strings"
)

// reply holds the success status and JSON payload for a completed operation.
// A 204 status indicates an empty response.
type reply struct {
	status int
	body   any
}

// problem is an expected API error whose value is the HTTP status.
// Unexpected errors are translated by writeProblem.
type problem int

// These problems classify request failures for the HTTP response.
const (
	badRequest    problem = 400
	unauthorized  problem = 401
	forbidden     problem = 403
	notFound      problem = 404
	badMediaType  problem = 415
	internalError problem = 500
)

// Error returns the standard HTTP reason phrase for p.
func (p problem) Error() string { return http.StatusText(int(p)) }

// errorBody is the JSON representation of a failed API operation.
type errorBody struct {
	// Code is the machine-readable error identifier.
	Code string `json:"code"`
	// Message is a client-safe description of the failure.
	Message string `json:"message"`
}

// errorsByStatus maps each problem to a stable client error code and message.
var errorsByStatus = map[problem]errorBody{
	badRequest:    {"invalid_request", "Invalid request."},
	unauthorized:  {"unauthorized", "A valid bearer token is required."},
	forbidden:     {"forbidden", "Permission denied."},
	notFound:      {"not_found", "Resource not found."},
	badMediaType:  {"unsupported_media_type", "Use application/json."},
	internalError: {"internal_error", "Internal service error."},
}

// writeReply sends the status and encodes the payload as JSON. A 204
// response has no body or JSON content type.
func writeReply(w http.ResponseWriter, res reply) {
	if res.status == http.StatusNoContent {
		w.WriteHeader(res.status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(res.status)
	_ = json.NewEncoder(w).Encode(res.body)
}

// writeProblem sends the JSON error for err. Unexpected errors are logged
// and mapped to a generic 500. A 401 includes WWW-Authenticate: Bearer.
func writeProblem(w http.ResponseWriter, err error, logger *slog.Logger) {
	var p problem
	if !errors.As(err, &p) {
		p = internalError
		logger.Error("Could not complete API operation", "event_name", "service.request.failed")
	}
	if p == unauthorized {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}
	writeReply(w, reply{int(p), errorsByStatus[p]})
}

// readStrings parses one application/json object. It requires every name in
// required, permits names in optional, and accepts only string values.
// Names are case-sensitive. An omitted optional field is absent from
// the result. Unsupported media types return 415 and malformed input
// returns 400. Call after checking authorization on existing resources.
func readStrings(r *http.Request, required []string, optional ...string) (map[string]string, error) {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		return nil, badMediaType
	}
	decoder := json.NewDecoder(r.Body)
	var input map[string]*string
	if err := decoder.Decode(&input); err != nil || input == nil {
		return nil, badRequest
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nil, badRequest
	}
	values := make(map[string]string, len(input))
	for key, value := range input {
		if value == nil || (!slices.Contains(required, key) && !slices.Contains(optional, key)) {
			return nil, badRequest
		}
		values[key] = *value
	}
	for _, key := range required {
		if _, ok := values[key]; !ok {
			return nil, badRequest
		}
	}
	return values, nil
}

// operation handles a request within the transaction owned by endpoint.run.
// Protected operations receive the authenticated user ID. Public operations
// receive an empty actor. Return a problem for an expected client failure.
type operation func(*sql.Tx, *http.Request, string) (reply, error)

// endpoint supplies the database, logger, and token verifier for API operations.
// The verifier returns the user ID represented by a signed token.
type endpoint struct {
	db     *sql.DB
	logger *slog.Logger
	verify func(string) (string, error)
}

// handle adapts op to HTTP and sets Cache-Control: no-store. Protected
// handlers require bearer authentication. Success is sent only after commit.
func (e endpoint) handle(op operation, protected bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		result, err := e.run(r, op, protected)
		if err != nil {
			writeProblem(w, err, e.logger)
			return
		}
		writeReply(w, result)
	}
}

// run verifies the bearer token for protected requests, then confirms the
// user exists within the request transaction. It rolls back if the operation
// fails and returns a commit error if the transaction cannot be committed.
func (e endpoint) run(r *http.Request, op operation, protected bool) (reply, error) {
	var actor string
	if protected {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return reply{}, unauthorized
		}
		var err error
		actor, err = e.verify(parts[1])
		if err != nil {
			return reply{}, unauthorized
		}
	}
	tx, err := e.db.BeginTx(r.Context(), nil)
	if err != nil {
		return reply{}, err
	}
	defer tx.Rollback()
	if protected {
		known, err := userExists(tx, r, actor)
		if err != nil {
			return reply{}, err
		}
		if !known {
			return reply{}, unauthorized
		}
	}
	res, err := op(tx, r, actor)
	if err != nil {
		return reply{}, err
	}
	return res, tx.Commit()
}

// userExists reports whether id is in the user roster visible to tx.
func userExists(tx *sql.Tx, r *http.Request, id string) (bool, error) {
	var exists bool
	err := tx.QueryRowContext(r.Context(), "SELECT EXISTS (SELECT 1 FROM users WHERE id = ?)", id).Scan(&exists)
	return exists, err
}

// issueDevToken handles POST /dev/tokens. It accepts a JSON object with a
// nonempty userId and returns 404 if that user is unknown. On success it
// returns 200 with accessToken, tokenType set to Bearer, and expiresIn in
// seconds. This local endpoint accepts a seeded user ID without credentials.
func issueDevToken(issue func(string) (string, error)) operation {
	return func(tx *sql.Tx, r *http.Request, _ string) (reply, error) {
		data, err := readStrings(r, []string{"userId"})
		if err != nil {
			return reply{}, err
		}
		id := data["userId"]
		if id == "" {
			return reply{}, badRequest
		}
		known, err := userExists(tx, r, id)
		if err != nil {
			return reply{}, err
		}
		if !known {
			return reply{}, notFound
		}
		signed, err := issue(id)
		return reply{http.StatusOK, map[string]any{
			"accessToken": signed, "tokenType": "Bearer", "expiresIn": int(tokenLifetime.Seconds()),
		}}, err
	}
}
