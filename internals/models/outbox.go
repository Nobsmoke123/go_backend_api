package models

import (
	"database/sql"
	"time"
)

type OutboxEvent struct {
	ID          string                 `json:"id"`
	EventType   string                 `json:"event_type"`
	Payload     map[string]interface{} `json:"payload"`
	CreatedAt   time.Time              `json:"created_at"`
	ProcessedAt sql.NullTime           `json:"processed_at"`
}
