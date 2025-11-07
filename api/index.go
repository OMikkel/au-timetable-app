package api

import (
	"log"
	"net/http"
)

type APIHandler struct {
	Requester *Requester
}

func NewAPIHandler() *APIHandler {
	requester, err := NewRequester()
	if err != nil {
		log.Fatalf("Failed to create requester: %v", err)
	}

	return &APIHandler{
		Requester: requester,
	}
}

func SendErrorResponse(w http.ResponseWriter, message string, statusCode int) {
	http.Error(w, message, statusCode)
	log.Printf("Error: %s, Status Code: %d", message, statusCode)
}
