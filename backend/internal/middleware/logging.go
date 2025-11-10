package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/OMikkel/au-timetable-app/backend/pkg/logger"
)

type responseWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func wrapResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{ResponseWriter: w}
}

func (rw *responseWriter) Status() int {
	return rw.status
}

func (rw *responseWriter) WriteHeader(code int) {
	if rw.wroteHeader {
		return
	}

	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
	rw.wroteHeader = true
}

// Logging creates a logging middleware
func Logging(isDevelopment bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					w.WriteHeader(http.StatusInternalServerError)
					logger.Error("Panic recovered", map[string]interface{}{
						"error": fmt.Sprintf("%v", err),
						"trace": string(debug.Stack()),
						"path":  r.URL.Path,
					})
				}
			}()

			start := time.Now()
			wrapped := wrapResponseWriter(w)
			next.ServeHTTP(wrapped, r)

			duration := time.Since(start)

			logFields := map[string]interface{}{
				"status":      wrapped.status,
				"method":      r.Method,
				"path":        r.URL.Path,
				"query":       r.URL.RawQuery,
				"duration_ms": duration.Milliseconds(),
				"client_ip":   r.RemoteAddr,
				"referer":     r.Referer(),
			}

			// Add more verbose fields in development
			if isDevelopment {
				logFields["user_agent"] = r.UserAgent()
			}

			if wrapped.status >= 500 {
				logger.Error("HTTP request", logFields)
			} else if wrapped.status >= 400 {
				logger.Warn("HTTP request", logFields)
			} else {
				logger.Info("HTTP request", logFields)
			}
		}

		return http.HandlerFunc(fn)
	}
}
