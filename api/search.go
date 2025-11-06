package api

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"test/decoder"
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

func (h *APIHandler) RoomHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	search := r.URL.Query().Get("search")
	if search == "" {
		http.Error(w, "Missing search parameter", http.StatusBadRequest)
		return
	}

	resp, err := h.Requester.RequestGetTimeTables(w, search)
	if err != nil {
		http.Error(w, "Failed to get timetables: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var payloadBuffer bytes.Buffer

	if _, err := payloadBuffer.ReadFrom(resp.Body); err != nil {
		http.Error(w, "Failed to read response from timetable service", http.StatusInternalServerError)
		return
	}

	d := decoder.NewDecoder(payloadBuffer)
	resObj, err := d.Decode()
	if err != nil {
		http.Error(w, "Failed to decode GWT-RPC payload: "+err.Error(), http.StatusInternalServerError)
		return
	}

	jsonString, err := json.Marshal(resObj)
	if err != nil {
		http.Error(w, "Failed to marshal decoded object to JSON: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(resp.StatusCode)
	_, err = io.Copy(w, bytes.NewReader(jsonString))
	if err != nil {
		http.Error(w, "Failed to write response: "+err.Error(), http.StatusInternalServerError)
		return
	}
}
