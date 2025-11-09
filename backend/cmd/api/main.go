package main

import (
	"log"
	"net/http"
	"os"
	"runtime/debug"
	"test/api"
	"time"

	"github.com/rs/cors"
)

type responseWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func main() {
	if os.Getenv("AUTH_TOKEN") == "" {
		log.Fatalf("AUTH_TOKEN environment variable is not set")
	}

	r := http.NewServeMux()

	apiHandler := api.NewAPIHandler()

	r.HandleFunc("/rooms", api.RoomHandler(apiHandler))
	r.HandleFunc("/schedule", api.ScheduleHandler(apiHandler))

	http.Handle("/", r)

	loggingRouter := LoggingMiddleware()

	corsHandler := cors.New(cors.Options{
		AllowedOrigins: []string{"au-rooms.omikkel.com"},
		AllowedMethods: []string{"GET", "OPTIONS"},
		AllowedHeaders: []string{"Authorization", "Content-Type", "X-CSRF-Token"},
	})
	authHandler := AuthMiddleware(os.Getenv("AUTH_TOKEN"))

	log.Printf("Starting server on :8080")
	log.Fatal(http.ListenAndServe(":8080", corsHandler.Handler(authHandler(loggingRouter(r)))))
}

func AuthMiddleware(authToken string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Example: Check for a specific header or token
			authHeader := r.Header.Get("Authorization")
			if authHeader != "Bearer "+authToken {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// LoggingMiddleware logs the incoming HTTP request & its duration.
func LoggingMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					w.WriteHeader(http.StatusInternalServerError)
					log.Println(
						"err", err,
						"trace", debug.Stack(),
					)
				}
			}()

			start := time.Now()
			wrapped := wrapResponseWriter(w)
			next.ServeHTTP(wrapped, r)
			log.Println(
				"status", wrapped.status,
				"method", r.Method,
				"path", r.URL.Path+"?"+r.URL.RawQuery,
				"duration", time.Since(start),
				"client_ip", r.RemoteAddr,
				"user_agent", r.UserAgent(),
				"referer", r.Referer(),
				"protocol", r.Proto,
				"host", r.Host,
			)
		}

		return http.HandlerFunc(fn)
	}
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
