package domain

import (
	"time"

	"github.com/google/uuid"
)

type Ticket struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`
	TenantID uuid.UUID `gorm:"type:uuid;index"`
	ConversationID uuid.UUID `gorm:"type:uuid;uniqueIndex"`
	Title string
	Description string
	Status string `gorm:"type:varchar(20);default:'open'"`
	Priority string `gorm:"type:varchar(20);default:'medium'"`
	AssignedAgentID *uuid.UUID `gorm:"type:uuid;index"`
	Conversation Conversation `gorm:"foreignKey:ConversationID"`
	CreatedAt time.Time
	UpdatedAt time.Time
}