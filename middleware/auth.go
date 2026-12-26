package middleware

import (
	"crypto/subtle"
	"log/slog"
	"net/http"
	"strings"
)

func APIKeyAuth(expectedKey string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"missing or invalid Authorization header"}`))
			slog.Warn("request rejected", "reason", "missing_auth_header", "method", r.Method, "path", r.URL.Path, "status", 401)
			return
		}

		providedKey := strings.TrimPrefix(authHeader, "Bearer ")
		if subtle.ConstantTimeCompare([]byte(providedKey), []byte(expectedKey)) != 1 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid API key"}`))
			slog.Warn("request rejected", "reason", "invalid_api_key", "method", r.Method, "path", r.URL.Path, "status", 401)
			return
		}

		next(w, r)
	}
}
