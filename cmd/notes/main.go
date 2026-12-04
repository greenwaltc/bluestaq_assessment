package main

import (
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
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

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		logger.Error("Cannot listen; check NOTES_ADDR and port availability",
			"event_name", "service.listen.failed")
		os.Exit(1)
	}

	server := &http.Server{Handler: routes(), ReadHeaderTimeout: 5 * time.Second}
	logger.Info("Listening for HTTP requests", "event_name", "service.listening", "address", listener.Addr().String())
	if err := server.Serve(listener); err != nil {
		logger.Error("HTTP server stopped unexpectedly", "event_name", "service.serve.failed")
		os.Exit(1)
	}
}
