package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"test/decoder"
	"test/logger"
	"test/parser"
)

func RoomHandler(h *APIHandler) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			logger.Warn("Invalid method for rooms endpoint", map[string]interface{}{
				"method": r.Method,
				"path":   r.URL.Path,
			})
			SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		search := r.URL.Query().Get("search")
		if search == "" {
			logger.Warn("Missing search parameter", map[string]interface{}{
				"path": r.URL.Path,
			})
			SendErrorResponse(w, "Missing search parameter", http.StatusBadRequest)
			return
		}

		logger.Info("Fetching rooms", map[string]interface{}{
			"search": search,
		})

		resp, err := h.Requester.RequestGetTimeTables(search)
		if err != nil {
			logger.Error("Failed to get timetables", map[string]interface{}{
				"search": search,
				"error":  err.Error(),
			})
			SendErrorResponse(w, "Failed to get timetables: "+err.Error(), http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()

		var payloadBuffer bytes.Buffer

		if _, err := payloadBuffer.ReadFrom(resp.Body); err != nil {
			logger.Error("Failed to read response", map[string]interface{}{
				"search": search,
				"error":  err.Error(),
			})
			SendErrorResponse(w, "Failed to read response from timetable service", http.StatusInternalServerError)
			return
		}

		d := decoder.NewDecoder(payloadBuffer)
		resObj, err := d.Decode()
		if err != nil {
			logger.Error("Failed to decode GWT-RPC payload", map[string]interface{}{
				"search": search,
				"error":  err.Error(),
			})
			SendErrorResponse(w, "Failed to decode GWT-RPC payload: "+err.Error(), http.StatusInternalServerError)
			return
		}

		simplifiedObj, err := parser.SimplifyDecodedObject(resObj)
		if err != nil {
			logger.Error("Failed to parse decoded object", map[string]interface{}{
				"search": search,
				"error":  err.Error(),
			})
			SendErrorResponse(w, "Failed to parse decoded object: "+err.Error(), http.StatusInternalServerError)
			return
		}

		jsonString, err := json.Marshal(simplifiedObj)
		if err != nil {
			logger.Error("Failed to marshal JSON", map[string]interface{}{
				"search": search,
				"error":  err.Error(),
			})
			SendErrorResponse(w, "Failed to marshal decoded object to JSON: "+err.Error(), http.StatusInternalServerError)
			return
		}

		logger.Info("Successfully fetched rooms", map[string]interface{}{
			"search":      search,
			"result_size": len(jsonString),
		})

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(resp.StatusCode)
		_, err = io.Copy(w, bytes.NewReader(jsonString))
		if err != nil {
			logger.Error("Failed to write response", map[string]interface{}{
				"search": search,
				"error":  err.Error(),
			})
			SendErrorResponse(w, "Failed to write response: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}
}
