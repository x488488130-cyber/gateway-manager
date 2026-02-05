package model

import "time"

type Service struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	AppID       string    `json:"app_id"`
	AppKey      string    `json:"app_key"`
	Description string    `json:"description"`
	Status      string    `json:"status"` // enabled, disabled
	CreatedAt   time.Time `json:"created_at"`
}
