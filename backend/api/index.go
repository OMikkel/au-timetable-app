package api

import (
	"net/http"
	"sync"
	"test/logger"
)

type APIHandler struct {
	Requester *Requester
	State     *RoomState
}

type RoomState struct {
	mu    sync.RWMutex
	Rooms map[string]string
}

func NewAPIHandler() *APIHandler {
	requester, err := NewRequester()
	if err != nil {
		logger.Fatal("Failed to create requester", map[string]interface{}{
			"error": err.Error(),
		})
	}

	return &APIHandler{
		Requester: requester,
		State: &RoomState{
			mu:    sync.RWMutex{},
			Rooms: make(map[string]string),
		},
	}
}

func SendErrorResponse(w http.ResponseWriter, message string, statusCode int) {
	http.Error(w, message, statusCode)
	logger.Error("Error response sent", map[string]interface{}{
		"message":     message,
		"status_code": statusCode,
	})
}
