package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/OMikkel/au-timetable-app/backend/internal/client/timetable"
	"github.com/OMikkel/au-timetable-app/backend/internal/state"
	"github.com/OMikkel/au-timetable-app/backend/pkg/gwtrpc/decoder"
	"github.com/OMikkel/au-timetable-app/backend/pkg/gwtrpc/encoder"
	"github.com/OMikkel/au-timetable-app/backend/pkg/gwtrpc/parser"
	"github.com/OMikkel/au-timetable-app/backend/pkg/logger"
)

type ScheduleService struct {
	timetableClient *timetable.Client
	roomState       *state.RoomState
}

func NewScheduleService(client *timetable.Client, roomState *state.RoomState) *ScheduleService {
	return &ScheduleService{
		timetableClient: client,
		roomState:       roomState,
	}
}

// GetSchedule retrieves the schedule for a room within the given date range
func (s *ScheduleService) GetSchedule(room string, dateRange encoder.ScheduleDateRange) ([]byte, error) {
	logger.Info("Fetching schedule", map[string]interface{}{
		"room": room,
		"from": fmt.Sprintf("%s:%s:%s", dateRange.From.Day, dateRange.From.Month, dateRange.From.Year),
		"to":   fmt.Sprintf("%s:%s:%s", dateRange.To.Day, dateRange.To.Month, dateRange.To.Year),
	})

	// Subscribe to room if not already subscribed
	if !s.roomState.IsSubscribed(room) {
		logger.Info("Subscribing to new room", map[string]interface{}{
			"room": room,
		})

		resp, err := s.timetableClient.SubscribeRoom(room)
		if err != nil {
			logger.Error("Failed to subscribe to room", map[string]interface{}{
				"room":  room,
				"error": err.Error(),
			})
			return nil, fmt.Errorf("failed to subscribe to room: %w", err)
		}
		if resp.StatusCode != http.StatusOK {
			logger.Error("Failed to subscribe to room - non-OK status", map[string]interface{}{
				"room":   room,
				"status": resp.Status,
			})
			return nil, fmt.Errorf("failed to subscribe to room: %s", resp.Status)
		}
		resp.Body.Close()

		s.roomState.Subscribe(room)
	}

	// Get schedule
	resp, err := s.timetableClient.GetSchedule(dateRange)
	if err != nil {
		logger.Error("Failed to get schedule", map[string]interface{}{
			"room":  room,
			"error": err.Error(),
		})
		return nil, fmt.Errorf("failed to get schedule: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		logger.Error("Failed to get schedule - non-OK status", map[string]interface{}{
			"room":   room,
			"status": resp.Status,
		})
		return nil, fmt.Errorf("failed to get schedule: %s", resp.Status)
	}
	defer resp.Body.Close()

	var payloadBuffer bytes.Buffer
	if _, err := payloadBuffer.ReadFrom(resp.Body); err != nil {
		logger.Error("Failed to read schedule response", map[string]interface{}{
			"room":  room,
			"error": err.Error(),
		})
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Decode payload
	d := decoder.NewDecoder(payloadBuffer)
	resObj, err := d.Decode()
	if err != nil {
		logger.Error("Failed to decode schedule payload", map[string]interface{}{
			"room":  room,
			"error": err.Error(),
		})
		return nil, fmt.Errorf("failed to decode payload: %w", err)
	}

	// Simplify response
	simplifiedObj, err := parser.SimplifyDecodedObject(resObj)
	if err != nil {
		logger.Error("Failed to parse schedule data", map[string]interface{}{
			"room":  room,
			"error": err.Error(),
		})
		return nil, fmt.Errorf("failed to parse data: %w", err)
	}

	// Serialize to JSON
	jsonString, err := json.Marshal(simplifiedObj)
	if err != nil {
		logger.Error("Failed to marshal schedule JSON", map[string]interface{}{
			"room":  room,
			"error": err.Error(),
		})
		return nil, fmt.Errorf("failed to marshal JSON: %w", err)
	}

	logger.Info("Successfully fetched schedule", map[string]interface{}{
		"room":        room,
		"result_size": len(jsonString),
	})

	return jsonString, nil
}

// UnsubscribeRoom unsubscribes from a room
func (s *ScheduleService) UnsubscribeRoom(room string) error {
	if !s.roomState.IsSubscribed(room) {
		return nil
	}

	resp, err := s.timetableClient.UnsubscribeRoom(room)
	if err != nil {
		logger.Error("Failed to unsubscribe from room", map[string]interface{}{
			"room":  room,
			"error": err.Error(),
		})
		return fmt.Errorf("failed to unsubscribe: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		logger.Error("Failed to unsubscribe from room - non-OK status", map[string]interface{}{
			"room":   room,
			"status": resp.Status,
		})
		return fmt.Errorf("failed to unsubscribe: %s", resp.Status)
	}

	s.roomState.Unsubscribe(room)
	return nil
}
