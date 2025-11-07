package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"test/decoder"
	"test/encoder"
	"test/parser"
)

func ScheduleHandler(h *APIHandler) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		room := r.URL.Query().Get("room")
		if room == "" {
			SendErrorResponse(w, "Missing room parameter", http.StatusBadRequest)
			return
		}
		dateRangeParam := r.URL.Query().Get("dateRange")
		dateParts := strings.Split(dateRangeParam, ":")
		if len(dateParts) != 6 {
			SendErrorResponse(w, "Invalid dateRange parameter", http.StatusBadRequest)
			return
		}
		dateRange := encoder.ScheduleDateRange{
			From: encoder.ScheduleDate{
				Day:   dateParts[0],
				Month: dateParts[1],
				Year:  dateParts[2],
			},
			To: encoder.ScheduleDate{
				Day:   dateParts[3],
				Month: dateParts[4],
				Year:  dateParts[5],
			},
		}

		// First subscribe to room
		resp, err := h.Requester.RequestSubscribeRoom(room)
		if err != nil {
			SendErrorResponse(w, "Failed to subscribe to room: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if resp.StatusCode != http.StatusOK {
			SendErrorResponse(w, "Failed to subscribe to room: received non-OK status: message: "+resp.Status, http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()

		// Get Schedule
		resp, err = h.Requester.RequestGetSchedule(dateRange)
		if err != nil {
			SendErrorResponse(w, "Failed to get schedule: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if resp.StatusCode != http.StatusOK {
			SendErrorResponse(w, "Failed to get schedule: received non-OK status: message: "+resp.Status, http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()

		var payloadBuffer bytes.Buffer
		if _, err := payloadBuffer.ReadFrom(resp.Body); err != nil {
			SendErrorResponse(w, "Failed to read response from timetable service", http.StatusInternalServerError)
			return
		}

		// Decode payload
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

		// Unsubcribe from room
		defer func() {
			resp, err := h.Requester.RequestUnsubscribeRoom(room)
			if err != nil {
				SendErrorResponse(w, "Failed to unsubscribe from room: "+err.Error(), http.StatusInternalServerError)
				return
			}
			if resp.StatusCode != http.StatusOK {
				SendErrorResponse(w, "Failed to unsubscribe from room: received non-OK status: message: "+resp.Status, http.StatusInternalServerError)
				return
			}
			defer resp.Body.Close()
		}()
	}
}
