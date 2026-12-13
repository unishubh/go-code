package models

import "time"

type HealthStatus struct {
	Status    string    `json:"status"`
	Service   string    `json:"service"`
	Database  string    `json:"database"`
	Timestamp time.Time `json:"timestamp"`
}

type PingResponse struct {
	Message string `json:"message"`
}
