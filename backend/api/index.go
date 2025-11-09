package api

import (
	"log"
	"net/http"
	"sync"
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
		log.Fatalf("Failed to create requester: %v", err)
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
	log.Printf("Error: %s, Status Code: %d", message, statusCode)
}
