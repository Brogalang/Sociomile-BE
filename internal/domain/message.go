package domain

import (
	"time"

	"github.com/google/uuid"
)

type Message struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	ConversationID uuid.UUID `gorm:"type:uuid;index"`

	SenderType string
	Message    string

	CreatedAt time.Time
}

type ConversationMessagesResponse struct {
	ConversationID uuid.UUID `json:"conversation_id"`
	Customer       Customer  `json:"customer"`
	Messages       []Message `json:"messages"`
}