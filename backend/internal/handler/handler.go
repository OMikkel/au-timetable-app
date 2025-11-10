package handler

import (
	"net/http"

	"github.com/OMikkel/au-timetable-app/backend/internal/service"
	"github.com/OMikkel/au-timetable-app/backend/pkg/logger"
)

// Handler holds dependencies for HTTP handlers
type Handler struct {
	roomService     *service.RoomService
	scheduleService *service.ScheduleService
}

func New(roomService *service.RoomService, scheduleService *service.ScheduleService) *Handler {
	return &Handler{
		roomService:     roomService,
		scheduleService: scheduleService,
	}
}

// SendErrorResponse writes an error response
func SendErrorResponse(w http.ResponseWriter, message string, statusCode int) {
	http.Error(w, message, statusCode)
	logger.Error("Error response sent", map[string]interface{}{
		"message":     message,
		"status_code": statusCode,
	})
}
