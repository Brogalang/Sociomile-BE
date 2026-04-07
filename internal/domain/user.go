package domain

import (
	"time"
	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	TenantID     uuid.UUID `gorm:"type:uuid;index"`
	Email        string    `gorm:"uniqueIndex"`
	PasswordHash string
	Role         string
	MessageSignature string `gorm:"type:text"`

	CreatedAt time.Time
	UpdatedAt time.Time
}