package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"test/decoder"
	"test/parser"
)

func RoomHandler(h *APIHandler) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		search := r.URL.Query().Get("search")
		if search == "" {
			SendErrorResponse(w, "Missing search parameter", http.StatusBadRequest)
			return
		}

		resp, err := h.Requester.RequestGetTimeTables(search)
		if err != nil {
			SendErrorResponse(w, "Failed to get timetables: "+err.Error(), http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()

		var payloadBuffer bytes.Buffer

		if _, err := payloadBuffer.ReadFrom(resp.Body); err != nil {
			SendErrorResponse(w, "Failed to read response from timetable service", http.StatusInternalServerError)
			return
		}

		d := decoder.NewDecoder(payloadBuffer)
		resObj, err := d.Decode()
		if err != nil {
			SendErrorResponse(w, "Failed to decode GWT-RPC payload: "+err.Error(), http.StatusInternalServerError)
			return
		}

		simplifiedObj, err := parser.SimplifyDecodedObject(resObj)
		if err != nil {
			SendErrorResponse(w, "Failed to parse decoded object: "+err.Error(), http.StatusInternalServerError)
			return
		}

		jsonString, err := json.Marshal(simplifiedObj)
		if err != nil {
			SendErrorResponse(w, "Failed to marshal decoded object to JSON: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(resp.StatusCode)
		_, err = io.Copy(w, bytes.NewReader(jsonString))
		if err != nil {
			SendErrorResponse(w, "Failed to write response: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}
}
