package domain

import (
	"time"

	"github.com/google/uuid"
)

type Customer struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	TenantID   uuid.UUID `gorm:"type:uuid;index"`
	ExternalID string    `gorm:"index"`
	Name       string

	CreatedAt time.Time
}