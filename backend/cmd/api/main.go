package main

import (
	"log"
	"net/http"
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
	r := http.NewServeMux()

	apiHandler := api.NewAPIHandler()

	r.HandleFunc("/rooms", api.RoomHandler(apiHandler))
	r.HandleFunc("/schedule", api.ScheduleHandler(apiHandler))

	http.Handle("/", r)

	loggingRouter := LoggingMiddleware()

	log.Printf("Starting server on :8080")
	log.Fatal(http.ListenAndServe(":8080", cors.Default().Handler(loggingRouter(r))))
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

	return
}
