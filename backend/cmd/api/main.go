package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"runtime/debug"
	"test/api"
	"test/logger"
	"time"

	"github.com/rs/cors"
)

type responseWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

type Config struct {
	AuthToken      string
	Port           string
	AllowedOrigins []string
	Development    bool
}

func loadConfig() (*Config, error) {
	authToken := os.Getenv("AUTH_TOKEN")
	if authToken == "" {
		return nil, fmt.Errorf("AUTH_TOKEN environment variable is not set")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// CORS: localhost for development, no external origins needed since backend is internal
	allowedOrigins := []string{"http://localhost:3000", "http://localhost:5080"}

	isDev := os.Getenv("DEVELOPMENT") == "true"

	return &Config{
		AuthToken:      authToken,
		Port:           port,
		AllowedOrigins: allowedOrigins,
		Development:    isDev,
	}, nil
}

func main() {
	config, err := loadConfig()
	if err != nil {
		logger.Fatal(err.Error(), nil)
		os.Exit(1)
	}

	logger.Info("Starting AU Room Schedule API", map[string]interface{}{
		"port":        config.Port,
		"development": config.Development,
		"go_version":  runtime.Version(),
		"num_cpu":     runtime.NumCPU(),
	})

	r := http.NewServeMux()

	apiHandler := api.NewAPIHandler()

	r.HandleFunc("/rooms", api.RoomHandler(apiHandler))
	r.HandleFunc("/schedule", api.ScheduleHandler(apiHandler))

	http.Handle("/", r)

	loggingRouter := LoggingMiddleware(config.Development)

	corsHandler := cors.New(cors.Options{
		AllowedOrigins: config.AllowedOrigins,
		AllowedMethods: []string{"GET", "OPTIONS"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
	})
	authHandler := AuthMiddleware(config.AuthToken)

	server := &http.Server{
		Addr:         ":" + config.Port,
		Handler:      corsHandler.Handler(authHandler(loggingRouter(r))),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	logger.Info("Server listening", map[string]interface{}{
		"address": server.Addr,
	})

	if err := server.ListenAndServe(); err != nil {
		logger.Fatal("Server failed to start", map[string]interface{}{
			"error": err.Error(),
		})
		os.Exit(1)
	}
}

func AuthMiddleware(authToken string) func(next http.Handler) http.Handler {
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

// LoggingMiddleware logs the incoming HTTP request & its duration using structured JSON logging.
func LoggingMiddleware(isDevelopment bool) func(http.Handler) http.Handler {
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
