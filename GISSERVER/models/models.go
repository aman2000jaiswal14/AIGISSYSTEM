package models

import "time"

// TelemetryPacket represents 4D telemetry data
type TelemetryPacket struct {
	EntityID  string    `json:"entity_id"`
	Timestamp time.Time `json:"timestamp"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Altitude  float64   `json:"altitude"`
	Heading   float64   `json:"heading"`
	Speed     float64   `json:"speed"`
	Battery   int       `json:"battery"`
	StatusMsg string    `json:"status_msg"`
}

// FleetEntity represents the registry entry in Postgres
type FleetEntity struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Status   string `json:"status"`
	Metadata string `json:"metadata"` // JSON string representation
}
