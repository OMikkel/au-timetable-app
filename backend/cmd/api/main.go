package main

import (
	"net/http"
	"os"
	"runtime"
	"time"

	"github.com/OMikkel/au-timetable-app/backend/internal/client/timetable"
	"github.com/OMikkel/au-timetable-app/backend/internal/config"
	"github.com/OMikkel/au-timetable-app/backend/internal/handler"
	"github.com/OMikkel/au-timetable-app/backend/internal/middleware"
	"github.com/OMikkel/au-timetable-app/backend/internal/service"
	"github.com/OMikkel/au-timetable-app/backend/internal/state"
	"github.com/OMikkel/au-timetable-app/backend/pkg/logger"
	"github.com/rs/cors"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Fatal(err.Error(), nil)
		os.Exit(1)
	}

	logger.Info("Starting AU Room Schedule API", map[string]interface{}{
		"port":        cfg.Port,
		"development": cfg.Development,
		"go_version":  runtime.Version(),
		"num_cpu":     runtime.NumCPU(),
	})

	// Initialize dependencies
	timetableClient, err := timetable.New()
	if err != nil {
		logger.Fatal("Failed to create timetable client", map[string]interface{}{
			"error": err.Error(),
		})
		os.Exit(1)
	}

	roomState := state.NewRoomState()
	roomService := service.NewRoomService(timetableClient)
	scheduleService := service.NewScheduleService(timetableClient, roomState)

	// Initialize handlers
	h := handler.New(roomService, scheduleService)

	// Setup routes
	mux := http.NewServeMux()
	mux.HandleFunc("/rooms", h.Rooms)
	mux.HandleFunc("/schedule", h.Schedule)

	// Setup middleware chain
	loggingMiddleware := middleware.Logging(cfg.Development)
	authMiddleware := middleware.Auth(cfg.AuthToken)

	corsHandler := cors.New(cors.Options{
		AllowedOrigins: cfg.AllowedOrigins,
		AllowedMethods: []string{"GET", "OPTIONS"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
	})

	// Assemble handler chain: CORS -> Auth -> Logging -> Routes
	handler := corsHandler.Handler(authMiddleware(loggingMiddleware(mux)))

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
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
