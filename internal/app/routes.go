package app

import (
	"log/slog"
	"net/http"
)

func (a *App) Handler() http.Handler {

	mux := http.NewServeMux()
	mux.HandleFunc("GET /static/", a.Static)
	mux.HandleFunc("GET /{$}", a.Get)
	mux.HandleFunc("POST /{$}", a.limiter.Limit(a.Post))

	// Simple health check
	mux.HandleFunc("GET /healthcheck", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex")
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte("OK")); err != nil {
			slog.Warn(
				"failed to write response",
				"path", r.URL.Path,
				"error", err,
			)
		}
	})

	cop := http.NewCrossOriginProtection()
	return cop.Handler(mux)
}
