package model

import "time"

type API struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Method      string    `json:"method"`
	Path        string    `json:"path"`
	Description string    `json:"description"`
	Status      string    `json:"status"` // enabled, disabled
	CreatedAt   time.Time `json:"created_at"`
}
