package service

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/OMikkel/au-timetable-app/backend/internal/client/timetable"
	"github.com/OMikkel/au-timetable-app/backend/pkg/gwtrpc/decoder"
	"github.com/OMikkel/au-timetable-app/backend/pkg/gwtrpc/parser"
	"github.com/OMikkel/au-timetable-app/backend/pkg/logger"
)

type RoomService struct {
	timetableClient *timetable.Client
}

func NewRoomService(client *timetable.Client) *RoomService {
	return &RoomService{
		timetableClient: client,
	}
}

// SearchRooms searches for rooms matching the given query
func (s *RoomService) SearchRooms(search string) ([]byte, error) {
	logger.Info("Fetching rooms", map[string]interface{}{
		"search": search,
	})

	resp, err := s.timetableClient.GetTimeTables(search)
	if err != nil {
		logger.Error("Failed to get timetables", map[string]interface{}{
			"search": search,
			"error":  err.Error(),
		})
		return nil, fmt.Errorf("failed to get timetables: %w", err)
	}
	defer resp.Body.Close()

	var payloadBuffer bytes.Buffer
	if _, err := payloadBuffer.ReadFrom(resp.Body); err != nil {
		logger.Error("Failed to read timetable response", map[string]interface{}{
			"search": search,
			"error":  err.Error(),
		})
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Decode GWT-RPC payload
	d := decoder.NewDecoder(payloadBuffer)
	resObj, err := d.Decode()
	if err != nil {
		logger.Error("Failed to decode GWT-RPC payload", map[string]interface{}{
			"search": search,
			"error":  err.Error(),
		})
		return nil, fmt.Errorf("failed to decode payload: %w", err)
	}

	// Simplify decoded object
	simplifiedObj, err := parser.SimplifyDecodedObject(resObj)
	if err != nil {
		logger.Error("Failed to parse decoded object", map[string]interface{}{
			"search": search,
			"error":  err.Error(),
		})
		return nil, fmt.Errorf("failed to parse object: %w", err)
	}

	// Marshal to JSON
	jsonString, err := json.Marshal(simplifiedObj)
	if err != nil {
		logger.Error("Failed to marshal JSON", map[string]interface{}{
			"search": search,
			"error":  err.Error(),
		})
		return nil, fmt.Errorf("failed to marshal JSON: %w", err)
	}

	logger.Info("Successfully fetched rooms", map[string]interface{}{
		"search":      search,
		"result_size": len(jsonString),
	})

	return jsonString, nil
}
