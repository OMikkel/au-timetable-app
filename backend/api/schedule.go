package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"test/decoder"
	"test/encoder"
	"test/logger"
	"test/parser"
)

func ScheduleHandler(h *APIHandler) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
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

		logger.Info("Fetching schedule", map[string]interface{}{
			"room": room,
			"from": from,
			"to":   to,
		})

		h.State.mu.RLock()
		_, exists := h.State.Rooms[room]
		h.State.mu.RUnlock()
		if !exists {
			logger.Info("Subscribing to new room", map[string]interface{}{
				"room": room,
			})
			// First subscribe to room
			resp, err := h.Requester.RequestSubscribeRoom(room)
			if err != nil {
				logger.Error("Failed to subscribe to room", map[string]interface{}{
					"room":  room,
					"error": err.Error(),
				})
				SendErrorResponse(w, "Failed to subscribe to room: "+err.Error(), http.StatusInternalServerError)
				return
			}
			if resp.StatusCode != http.StatusOK {
				logger.Error("Failed to subscribe to room - non-OK status", map[string]interface{}{
					"room":   room,
					"status": resp.Status,
				})
				SendErrorResponse(w, "Failed to subscribe to room: received non-OK status: message: "+resp.Status, http.StatusInternalServerError)
				return
			}
			defer resp.Body.Close()

			h.State.mu.Lock()
			h.State.Rooms[room] = "subscribed"
			h.State.mu.Unlock()
		}

		// Get Schedule
		resp, err := h.Requester.RequestGetSchedule(dateRange)
		if err != nil {
			logger.Error("Failed to get schedule", map[string]interface{}{
				"room":  room,
				"error": err.Error(),
			})
			SendErrorResponse(w, "Failed to get schedule: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if resp.StatusCode != http.StatusOK {
			logger.Error("Failed to get schedule - non-OK status", map[string]interface{}{
				"room":   room,
				"status": resp.Status,
			})
			SendErrorResponse(w, "Failed to get schedule: received non-OK status: message: "+resp.Status, http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()

		var payloadBuffer bytes.Buffer
		if _, err := payloadBuffer.ReadFrom(resp.Body); err != nil {
			logger.Error("Failed to read schedule response", map[string]interface{}{
				"room":  room,
				"error": err.Error(),
			})
			SendErrorResponse(w, "Failed to read response from timetable service", http.StatusInternalServerError)
			return
		}

		// Decode payload
		d := decoder.NewDecoder(payloadBuffer)
		resObj, err := d.Decode()
		if err != nil {
			logger.Error("Failed to decode schedule payload", map[string]interface{}{
				"room":  room,
				"error": err.Error(),
			})
			SendErrorResponse(w, "Failed to decode GWT-RPC payload: "+err.Error(), http.StatusInternalServerError)
			return
		}
		simplifiedObj, err := parser.SimplifyDecodedObject(resObj)
		if err != nil {
			logger.Error("Failed to parse schedule data", map[string]interface{}{
				"room":  room,
				"error": err.Error(),
			})
			SendErrorResponse(w, "Failed to parse decoded object: "+err.Error(), http.StatusInternalServerError)
			return
		}

		jsonString, err := json.Marshal(simplifiedObj)
		if err != nil {
			logger.Error("Failed to marshal schedule JSON", map[string]interface{}{
				"room":  room,
				"error": err.Error(),
			})
			SendErrorResponse(w, "Failed to marshal decoded object to JSON: "+err.Error(), http.StatusInternalServerError)
			return
		}

		logger.Info("Successfully fetched schedule", map[string]interface{}{
			"room":        room,
			"from":        from,
			"to":          to,
			"result_size": len(jsonString),
		})

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(resp.StatusCode)
		_, err = io.Copy(w, bytes.NewReader(jsonString))
		if err != nil {
			logger.Error("Failed to write schedule response", map[string]interface{}{
				"room":  room,
				"error": err.Error(),
			})
			SendErrorResponse(w, "Failed to write response: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Unsubscribe from room
		defer func() {
			h.State.mu.RLock()
			_, exists := h.State.Rooms[room]
			h.State.mu.RUnlock()
			if !exists {
				return
			}

			resp, err := h.Requester.RequestUnsubscribeRoom(room)
			if err != nil {
				logger.Error("Failed to unsubscribe from room", map[string]interface{}{
					"room":  room,
					"error": err.Error(),
				})
				SendErrorResponse(w, "Failed to unsubscribe from room: "+err.Error(), http.StatusInternalServerError)
				return
			}
			if resp.StatusCode != http.StatusOK {
				logger.Error("Failed to unsubscribe from room - non-OK status from timetable service", map[string]interface{}{
					"room":   room,
					"status": resp.Status,
				})
				SendErrorResponse(w, "Failed to unsubscribe from room: received non-OK status: message: "+resp.Status, http.StatusInternalServerError)
				return
			}
			defer resp.Body.Close()

			h.State.mu.Lock()
			delete(h.State.Rooms, room)
			h.State.mu.Unlock()
		}()
	}
}
