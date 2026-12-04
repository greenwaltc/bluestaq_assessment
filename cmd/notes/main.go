package main

import (
	"context"
	"crypto/tls"
	"database/sql"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// routes registers the unauthenticated GET /healthz probe.
// The probe reports that HTTP requests are being served.
func routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"status":"ok"}`+"\n")
	})
	return mux
}

// main initializes local TLS, the database, and the demo token issuer before
// serving requests on a loopback address. It logs lifecycle events as JSON
// to standard output and exits with status 1 on startup or serving failures.
func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	addr := os.Getenv("NOTES_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}

	addr, local := loopbackAddress(addr)
	if !local {
		logger.Error("Use a loopback listen address", "event_name", "service.listen.failed")
		os.Exit(1)
	}
	cert, err := localCertificate(filepath.Join(dataDirectory(), "tls"))
	if err != nil {
		logger.Error("Cannot load development TLS material", "event_name", "service.tls.failed")
		os.Exit(1)
	}

	db, err := openDatabase(context.Background(), dataDirectory())
	if err != nil {
		logger.Error("Cannot initialize local SQLite database", "event_name", "service.database.failed")
		os.Exit(1)
	}
	defer db.Close()

	issue, verify, err := localTokens()
	if err != nil {
		logger.Error("Cannot initialize local token issuer", "event_name", "service.issuer.failed")
		os.Exit(1)
	}

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		logger.Error("Cannot listen; check NOTES_ADDR and port availability",
			"event_name", "service.listen.failed")
		os.Exit(1)
	}

	server := &http.Server{Handler: apiRoutes(db, logger, issue, verify), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}},
	}
	logger.Info("Listening for HTTP requests", "event_name", "service.listening", "address", listener.Addr().String())
	if err := server.ServeTLS(listener, "", ""); err != nil {
		logger.Error("HTTP server stopped unexpectedly", "event_name", "service.serve.failed")
		os.Exit(1)
	}
}

// dataDirectory returns NOTES_DATA_DIR when set to a nonempty value.
// Otherwise it returns .local/team-notes relative to the working directory.
func dataDirectory() string {
	if dir := os.Getenv("NOTES_DATA_DIR"); dir != "" {
		return dir
	}
	return ".local/team-notes"
}

// apiRoutes binds the health probe and API operations to their HTTP methods
// and paths. Health and token issuance are public. All other operations
// use verify to authenticate the bearer token and resolve a user ID.
func apiRoutes(db *sql.DB, logger *slog.Logger, issue, verify func(string) (string, error)) *http.ServeMux {
	mux := routes()
	api := endpoint{db: db, logger: logger, verify: verify}
	mux.HandleFunc("POST /dev/tokens", api.handle(issueDevToken(issue), false))
	mux.HandleFunc("POST /notes", api.handle(createNote, true))
	mux.HandleFunc("GET /notes", api.handle(listNotes, true))
	mux.HandleFunc("GET /notes/{id}", api.handle(getNote, true))
	mux.HandleFunc("PUT /notes/{id}", api.handle(replaceNote, true))
	mux.HandleFunc("DELETE /notes/{id}", api.handle(deleteNote, true))
	mux.HandleFunc("GET /notes/{id}/grants", api.handle(listGrants, true))
	mux.HandleFunc("PUT /notes/{id}/grants/{type}/{recipientId}", api.handle(setGrant, true))
	mux.HandleFunc("DELETE /notes/{id}/grants/{type}/{recipientId}", api.handle(revokeGrant, true))
	mux.HandleFunc("PUT /teams/{teamId}/members/{userId}", api.handle(addMember, true))
	mux.HandleFunc("DELETE /teams/{teamId}/members/{userId}", api.handle(removeMember, true))
	return mux
}
