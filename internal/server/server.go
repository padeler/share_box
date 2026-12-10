// Package server wires HTTP routes, middleware and server limits.
package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/padeler/share_box/internal/config"
)

// Server limits. WriteTimeout is deliberately unset: large downloads and video streams
// may legitimately run for a long time; per-route deadlines are applied where needed.
const (
	readHeaderTimeout = 10 * time.Second
	readTimeout       = 30 * time.Second
	idleTimeout       = 60 * time.Second
	maxHeaderBytes    = 16 << 10
)

// New builds the HTTP server for the given configuration.
func New(cfg config.Config, logger *slog.Logger) *http.Server {
	return &http.Server{
		Addr:              cfg.Listen,
		Handler:           Handler(logger),
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		IdleTimeout:       idleTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}
}

// Handler returns the full middleware-wrapped route tree.
func Handler(logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealth)
	mux.HandleFunc("/", http.NotFound)

	// Outermost first: log → recover → headers → method guard → routes.
	var h http.Handler = mux
	h = allowMethods(h)
	h = securityHeaders(h)
	h = recoverPanics(logger)(h)
	h = accessLog(logger)(h)
	return h
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok\n"))
}
