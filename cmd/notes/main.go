package main

import (
	"context"
	"crypto/tls"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"status":"ok"}`+"\n")
	})
	return mux
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	addr := os.Getenv("NOTES_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}

	if !loopbackAddress(addr) {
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

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		logger.Error("Cannot listen; check NOTES_ADDR and port availability",
			"event_name", "service.listen.failed")
		os.Exit(1)
	}

	server := &http.Server{Handler: routes(), ReadHeaderTimeout: 5 * time.Second,
		TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}},
	}
	logger.Info("Listening for HTTP requests", "event_name", "service.listening", "address", listener.Addr().String())
	if err := server.ServeTLS(listener, "", ""); err != nil {
		logger.Error("HTTP server stopped unexpectedly", "event_name", "service.serve.failed")
		os.Exit(1)
	}
}

func dataDirectory() string {
	if dir := os.Getenv("NOTES_DATA_DIR"); dir != "" {
		return dir
	}
	return ".local/team-notes"
}
