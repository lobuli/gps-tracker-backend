package models

import "time"

type LocationUpdate struct {
	MessageID      string                 `json:"message_id,omitempty"`
	DeviceID       string                 `json:"device_id"`
	Timestamp      time.Time              `json:"timestamp"`
	Latitude       float64                `json:"latitude"`
	Longitude      float64                `json:"longitude"`
	AltitudeMeters *float64               `json:"altitude_m,omitempty"`
	SpeedKPH       *float64               `json:"speed_kph,omitempty"`
	HeadingDegrees *float64               `json:"heading_deg,omitempty"`
	HDOP           *float64               `json:"hdop,omitempty"`
	Satellites     *int                   `json:"satellites,omitempty"`
	Source         string                 `json:"source,omitempty"`
	Buffered       bool                   `json:"buffered,omitempty"`
	Meta           map[string]interface{} `json:"meta,omitempty"`
}

type StoredUpdate struct {
	LocationUpdate
	ReceivedAt  time.Time `json:"received_at"`
	Fingerprint string    `json:"fingerprint"`
}

type IngestResponse struct {
	Status      string    `json:"status"`
	Fingerprint string    `json:"fingerprint"`
	ReceivedAt  time.Time `json:"received_at"`
	Reason      string    `json:"reason,omitempty"`
}

type BulkRequest struct {
	Updates []LocationUpdate `json:"updates"`
}

type BulkItemResult struct {
	Index       int    `json:"index"`
	Status      string `json:"status"`
	Reason      string `json:"reason,omitempty"`
	Fingerprint string `json:"fingerprint,omitempty"`
}

type BulkResponse struct {
	Received   int              `json:"received"`
	Inserted   int              `json:"inserted"`
	Duplicates int              `json:"duplicates"`
	Invalid    int              `json:"invalid"`
	Results    []BulkItemResult `json:"results"`
}