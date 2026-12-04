package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"restapi-watermark-remove/internal/http/response"
	"restapi-watermark-remove/internal/jwt"
	"strings"
)

func Auth(manager *jwt.Manager, log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")

			if authHeader == "" {
				err := response.WriteError(w, http.StatusUnauthorized, response.NewDataErrorResponse(response.ErrorUnauthorized, "user is not authorized"))
				if err != nil {
					log.ErrorContext(r.Context(), "error writing response", err)
					return
				}
				log.ErrorContext(r.Context(), "header auth is empty")
				return
			}

			parts := strings.Fields(authHeader)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				err := response.WriteError(w, http.StatusUnauthorized, response.NewDataErrorResponse(response.ErrorUnauthorized, "user is not authorized"))
				if err != nil {
					log.ErrorContext(r.Context(), "error writing response", err)
					return
				}
				log.ErrorContext(r.Context(), "header auth is empty")
				return
			}
			claims, err := manager.ParseAccessToken(parts[1])
			if err != nil {
				writeErr := response.WriteError(w, http.StatusUnauthorized, response.NewDataErrorResponse(response.ErrorUnauthorized, "invalid access token"))
				if writeErr != nil {
					log.ErrorContext(r.Context(), "error writing response", err)
					return
				}
				log.ErrorContext(r.Context(), "failed to parse access token", "error", err)
				return
			}

			ctx := context.WithValue(r.Context(), "jwt_claims", claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
