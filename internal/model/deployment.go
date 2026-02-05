package model

import (
	"encoding/json"
	"time"
)

type Deployment struct {
	ID          string          `json:"id"`
	Version     int             `json:"version"`
	Config      json.RawMessage `json:"config"`
	Description string          `json:"description"`
	IsActive    bool            `json:"is_active"`
	CreatedAt   time.Time       `json:"created_at"`
}

type ConfigSnapshot struct {
	Routes   []Route   `json:"routes"`
	Services []Service `json:"services"`
	APIs     []API     `json:"apis"`
}
