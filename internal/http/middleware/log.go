package middleware

import (
	"log/slog"
	"net/http"
)

func Log(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			log.InfoContext(r.Context(), "method", r.Method, "path", r.URL.Path)

			next.ServeHTTP(w, r)
		})
	}
}
