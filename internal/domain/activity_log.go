package domain

import (
	"time"

	"github.com/google/uuid"
)

type ActivityLog struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	Entity    string
	EntityID  uuid.UUID
	Event     string
	Metadata  string
	CreatedAt time.Time
}

type Event struct {
	Type string                 `json:"type"`
	Data map[string]interface{} `json:"data"`
}