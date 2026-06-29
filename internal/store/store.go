package store

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"gps-tracker-backend/internal/models"
	"math"
	"sort"
	"strings"
	"sync"
	"time"
)

type Store struct {
	mu       sync.RWMutex
	byDevice map[string][]models.StoredUpdate
	seen     map[string]struct{}
}

func New() *Store {
	return &Store{
		byDevice: make(map[string][]models.StoredUpdate),
		seen:     make(map[string]struct{}),
	}
}

func (s *Store) Insert(update models.LocationUpdate) (models.StoredUpdate, bool, error) {
	if err := validateUpdate(update); err != nil {
		return models.StoredUpdate{}, false, err
	}

	fingerprint := dedupeKey(update)
	now := time.Now().UTC()
	stored := models.StoredUpdate{
		LocationUpdate: update,
		ReceivedAt:     now,
		Fingerprint:    fingerprint,
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.seen[fingerprint]; exists {
		return stored, false, nil
	}

	s.seen[fingerprint] = struct{}{}
	s.byDevice[update.DeviceID] = append(s.byDevice[update.DeviceID], stored)
	return stored, true, nil
}

func (s *Store) Latest(deviceID string) (models.StoredUpdate, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	updates, ok := s.byDevice[deviceID]
	if !ok || len(updates) == 0 {
		return models.StoredUpdate{}, false
	}

	latest := updates[0]
	for i := 1; i < len(updates); i++ {
		if updates[i].Timestamp.After(latest.Timestamp) {
			latest = updates[i]
		}
	}
	return latest, true
}

func (s *Store) History(deviceID string, from, to *time.Time, limit int) []models.StoredUpdate {
	s.mu.RLock()
	updates := append([]models.StoredUpdate(nil), s.byDevice[deviceID]...)
	s.mu.RUnlock()

	filtered := make([]models.StoredUpdate, 0, len(updates))
	for _, u := range updates {
		if from != nil && u.Timestamp.Before(*from) {
			continue
		}
		if to != nil && u.Timestamp.After(*to) {
			continue
		}
		filtered = append(filtered, u)
	}

	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].Timestamp.Before(filtered[j].Timestamp)
	})

	if limit > 0 && len(filtered) > limit {
		return filtered[len(filtered)-limit:]
	}
	return filtered
}

func validateUpdate(update models.LocationUpdate) error {
	if strings.TrimSpace(update.DeviceID) == "" {
		return errors.New("device_id is required")
	}
	if update.Timestamp.IsZero() {
		return errors.New("timestamp is required in RFC3339 format")
	}
	if math.IsNaN(update.Latitude) || update.Latitude < -90 || update.Latitude > 90 {
		return errors.New("latitude must be between -90 and 90")
	}
	if math.IsNaN(update.Longitude) || update.Longitude < -180 || update.Longitude > 180 {
		return errors.New("longitude must be between -180 and 180")
	}
	if update.Source != "" {
		src := strings.ToLower(update.Source)
		if src != "lorawan" && src != "cellular" {
			return errors.New("source must be lorawan or cellular when provided")
		}
	}
	return nil
}

func dedupeKey(update models.LocationUpdate) string {
	if strings.TrimSpace(update.MessageID) != "" {
		return "mid:" + strings.TrimSpace(update.MessageID)
	}

	h := sha1.New()
	_, _ = h.Write([]byte(fmt.Sprintf("%s|%d|%.6f|%.6f|%s",
		update.DeviceID,
		update.Timestamp.UTC().UnixNano(),
		update.Latitude,
		update.Longitude,
		strings.ToLower(update.Source),
	)))
	return "fp:" + hex.EncodeToString(h.Sum(nil))
}
