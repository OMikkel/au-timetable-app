package handler

import (
	"bytes"
	"io"
	"net/http"
	"strings"

	"github.com/OMikkel/au-timetable-app/backend/pkg/gwtrpc/encoder"
	"github.com/OMikkel/au-timetable-app/backend/pkg/logger"
)

// Schedule handles GET /schedule?room=<id>&from=<date>&to=<date>
func (h *Handler) Schedule(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		logger.Warn("Invalid method for schedule endpoint", map[string]interface{}{
			"method": r.Method,
			"path":   r.URL.Path,
		})
		SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	room := r.URL.Query().Get("room")
	if room == "" {
		logger.Warn("Missing room parameter", map[string]interface{}{
			"path": r.URL.Path,
		})
		SendErrorResponse(w, "Missing room parameter", http.StatusBadRequest)
		return
	}

	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	if from == "" || to == "" {
		logger.Warn("Missing date parameters", map[string]interface{}{
			"room": room,
			"from": from,
			"to":   to,
		})
		SendErrorResponse(w, "Missing from or to parameter", http.StatusBadRequest)
		return
	}

	// Parse date parameters (format: day:month:year)
	fromParts := strings.Split(from, ":")
	if len(fromParts) != 3 {
		logger.Warn("Invalid from parameter format", map[string]interface{}{
			"room": room,
			"from": from,
		})
		SendErrorResponse(w, "Invalid from parameter", http.StatusBadRequest)
		return
	}

	toParts := strings.Split(to, ":")
	if len(toParts) != 3 {
		logger.Warn("Invalid to parameter format", map[string]interface{}{
			"room": room,
			"to":   to,
		})
		SendErrorResponse(w, "Invalid to parameter", http.StatusBadRequest)
		return
	}

	// Unsubscribe from room when handler completes
	defer func() {
		_ = h.scheduleService.UnsubscribeRoom(room)
	}()

	dateRange := encoder.ScheduleDateRange{
		From: encoder.ScheduleDate{
			Day:   fromParts[0],
			Month: fromParts[1],
			Year:  fromParts[2],
		},
		To: encoder.ScheduleDate{
			Day:   toParts[0],
			Month: toParts[1],
			Year:  toParts[2],
		},
	}

	jsonString, err := h.scheduleService.GetSchedule(room, dateRange)
	if err != nil {
		SendErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := io.Copy(w, bytes.NewReader(jsonString)); err != nil {
		logger.Error("Failed to write schedule response", map[string]interface{}{
			"room":  room,
			"error": err.Error(),
		})
		// Response already started, can't send error
		return
	}
}
