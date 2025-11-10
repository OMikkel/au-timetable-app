package middleware

import (
	"encoding/json"
	"net/http"

	"github.com/OMikkel/au-timetable-app/backend/pkg/logger"
)

// Auth creates an authentication middleware
func Auth(authToken string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader != "Bearer "+authToken {
				logger.Warn("Unauthorized request", map[string]interface{}{
					"path":      r.URL.Path,
					"client_ip": r.RemoteAddr,
					"method":    r.Method,
				})
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
