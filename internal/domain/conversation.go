package domain

import (
	"time"

	"github.com/google/uuid"
)

type Conversation struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`
	TenantID uuid.UUID `gorm:"type:uuid;index:idx_tenant_status"`
	CustomerID uuid.UUID `gorm:"type:uuid;index"`
	Status string `gorm:"type:varchar(20);index:idx_tenant_status"`
	AssignedAgentID *uuid.UUID `gorm:"type:uuid;index"`
	LastMessageAt time.Time `gorm:"index"`
	UnreadCount int `gorm:"default:0"`
	Escalated bool `gorm:"default:false"`
	Customer Customer `gorm:"foreignKey:CustomerID"`
	Messages []Message
	Ticket *Ticket
	CreatedAt time.Time
	UpdatedAt time.Time
}