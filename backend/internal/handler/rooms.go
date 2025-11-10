package handler

import (
	"bytes"
	"io"
	"net/http"
)

// Rooms handles GET /rooms?search=<query>
func (h *Handler) Rooms(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	search := r.URL.Query().Get("search")
	if search == "" {
		SendErrorResponse(w, "Missing search parameter", http.StatusBadRequest)
		return
	}

	jsonString, err := h.roomService.SearchRooms(search)
	if err != nil {
		SendErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := io.Copy(w, bytes.NewReader(jsonString)); err != nil {
		// Response already started, can't send error
		return
	}
}
