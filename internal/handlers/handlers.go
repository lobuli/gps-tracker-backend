package handlers

import (
	"encoding/json"
	"gps-tracker-backend/internal/models"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type LocationStore interface {
	Insert(update models.LocationUpdate) (models.StoredUpdate, bool, error)
	Latest(deviceID string) (models.StoredUpdate, bool)
	History(deviceID string, from, to *time.Time, limit int) []models.StoredUpdate
}

type EventBroadcaster interface {
	ServeWS(w http.ResponseWriter, r *http.Request)
	Publish(update models.StoredUpdate)
}

func Register(mux *http.ServeMux, store LocationStore, broadcaster EventBroadcaster) {
	mux.HandleFunc("/healthz", healthHandler)
	mux.HandleFunc("/v1/locations", locationsHandler(store, broadcaster))
	mux.HandleFunc("/v1/locations/bulk", bulkLocationsHandler(store, broadcaster))
	mux.HandleFunc("/v1/devices/", deviceHandler(store))
	if broadcaster != nil {
		mux.HandleFunc("/v1/ws/locations", broadcaster.ServeWS)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func locationsHandler(store LocationStore, broadcaster EventBroadcaster) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}

		var payload models.LocationUpdate
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload"})
			return
		}

		stored, inserted, err := store.Insert(payload)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}

		status := "duplicate"
		reason := "already ingested"
		code := http.StatusOK
		if inserted {
			status = "inserted"
			reason = ""
			code = http.StatusCreated
			if broadcaster != nil {
				broadcaster.Publish(stored)
			}
		}

		writeJSON(w, code, models.IngestResponse{
			Status:      status,
			Reason:      reason,
			Fingerprint: stored.Fingerprint,
			ReceivedAt:  stored.ReceivedAt,
		})
	}
}

func bulkLocationsHandler(store LocationStore, broadcaster EventBroadcaster) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}

		var req models.BulkRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload"})
			return
		}
		if len(req.Updates) == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "updates array is required"})
			return
		}

		resp := models.BulkResponse{
			Received: len(req.Updates),
			Results:  make([]models.BulkItemResult, 0, len(req.Updates)),
		}

		for i, u := range req.Updates {
			stored, inserted, err := store.Insert(u)
			if err != nil {
				resp.Invalid++
				resp.Results = append(resp.Results, models.BulkItemResult{Index: i, Status: "invalid", Reason: err.Error()})
				continue
			}
			if inserted {
				resp.Inserted++
				resp.Results = append(resp.Results, models.BulkItemResult{Index: i, Status: "inserted", Fingerprint: stored.Fingerprint})
				if broadcaster != nil {
					broadcaster.Publish(stored)
				}
				continue
			}
			resp.Duplicates++
			resp.Results = append(resp.Results, models.BulkItemResult{Index: i, Status: "duplicate", Reason: "already ingested", Fingerprint: stored.Fingerprint})
		}

		writeJSON(w, http.StatusOK, resp)
	}
}

func deviceHandler(store LocationStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) != 4 || parts[0] != "v1" || parts[1] != "devices" {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}

		deviceID := parts[2]
		resource := parts[3]
		if strings.TrimSpace(deviceID) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "device id is required"})
			return
		}

		switch resource {
		case "latest":
			handleLatestLocation(w, r, store, deviceID)
		case "history":
			handleHistory(w, r, store, deviceID)
		default:
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		}
	}
}

func handleLatestLocation(w http.ResponseWriter, r *http.Request, store LocationStore, deviceID string) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	latest, ok := store.Latest(deviceID)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "device has no location data"})
		return
	}
	writeJSON(w, http.StatusOK, latest)
}

func handleHistory(w http.ResponseWriter, r *http.Request, store LocationStore, deviceID string) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var (
		from *time.Time
		to   *time.Time
	)

	fromRaw := r.URL.Query().Get("from")
	if fromRaw != "" {
		t, err := time.Parse(time.RFC3339, fromRaw)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "from must be RFC3339"})
			return
		}
		from = &t
	}

	toRaw := r.URL.Query().Get("to")
	if toRaw != "" {
		t, err := time.Parse(time.RFC3339, toRaw)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "to must be RFC3339"})
			return
		}
		to = &t
	}

	limit := 200
	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		v, err := strconv.Atoi(rawLimit)
		if err != nil || v <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "limit must be a positive integer"})
			return
		}
		if v > 5000 {
			v = 5000
		}
		limit = v
	}

	history := store.History(deviceID, from, to, limit)
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"device_id": deviceID,
		"count":     len(history),
		"items":     history,
	})
}

func writeJSON(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("error writing response: %v", err)
	}
}
