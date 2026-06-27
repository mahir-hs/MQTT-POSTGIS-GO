package models

import "time"

// Device represents an IoT device sending GPS data
type Device struct {
	ID        string    `db:"id"`
	IMEI      string    `db:"imei"` // International Mobile Equipment Identity
	Name      string    `db:"name"`
	Status    string    `db:"status"` // active, inactive, offline
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

// Location represents a single GPS location update from a device
type Location struct {
	ID         string    `db:"id"`
	DeviceID   string    `db:"device_id"`
	Latitude   float64   `db:"latitude"`
	Longitude  float64   `db:"longitude"`
	Altitude   float64   `db:"altitude"`
	Speed      float64   `db:"speed"`       // km/h
	Heading    float64   `db:"heading"`     // degrees
	Accuracy   float64   `db:"accuracy"`    // meters
	Timestamp  time.Time `db:"timestamp"`   // when device recorded the location
	ReceivedAt time.Time `db:"received_at"` // when backend received it
}

// LocationRequest is what the API receives
type LocationRequest struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Altitude  float64 `json:"altitude"`
	Speed     float64 `json:"speed"`
	Heading   float64 `json:"heading"`
	Accuracy  float64 `json:"accuracy"`
	Timestamp int64   `json:"timestamp"` // Unix timestamp
}

// LocationResponse is what the API returns
type LocationResponse struct {
	ID        string    `json:"id"`
	DeviceID  string    `json:"device_id"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Altitude  float64   `json:"altitude"`
	Speed     float64   `json:"speed"`
	Heading   float64   `json:"heading"`
	Accuracy  float64   `json:"accuracy"`
	Timestamp time.Time `json:"timestamp"`
}

// LiveLocation represents cached current position
type LiveLocation struct {
	DeviceID  string    `json:"device_id"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Altitude  float64   `json:"altitude"`
	Speed     float64   `json:"speed"`
	Heading   float64   `json:"heading"`
	Timestamp time.Time `json:"timestamp"`
	UpdatedAt time.Time `json:"updated_at"`
}
