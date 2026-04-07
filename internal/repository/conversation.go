package repository

import (
	"sociomile/internal/domain"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ConversationRepository interface {
	GetConversations(offset int, limit int) ([]domain.Conversation, int64, error)
	CreateMessage(msg *domain.Message) error
	UpdateLastMessage(conversationID uuid.UUID) error
	GetMessages(conversationID uuid.UUID) (*domain.ConversationMessagesResponse, error)
	MarkAsRead(conversationID uuid.UUID) error
	UpdateEscalated(conversationID uuid.UUID, escalated bool) error
	UpdateStatus(id uuid.UUID, status string) error
}

type conversationRepository struct {
	db *gorm.DB
}

func NewConversationRepository(db *gorm.DB) ConversationRepository {
	return &conversationRepository{db}
}

func (r *conversationRepository) GetConversations(offset int, limit int) ([]domain.Conversation, int64, error) {

	var conversations []domain.Conversation
	var total int64

	r.db.Model(&domain.Conversation{}).Count(&total)

	err := r.db.
		Preload("Customer").
		Preload("Messages").
		Order("last_message_at desc").
		Limit(limit).
		Offset(offset).
		Find(&conversations).Error

	return conversations, total, err
}

func (r *conversationRepository) CreateMessage(msg *domain.Message) error {
	return r.db.Create(msg).Error
}

func (r *conversationRepository) UpdateLastMessage(conversationID uuid.UUID) error {
	return r.db.Model(&domain.Conversation{}).
		Where("id = ?", conversationID).
		Update("last_message_at", time.Now()).Error
}

func (r *conversationRepository) GetMessages(conversationID uuid.UUID) (*domain.ConversationMessagesResponse, error) {

	var conv domain.Conversation
	var messages []domain.Message

	err := r.db.
		Preload("Customer").
		First(&conv, "id = ?", conversationID).Error
	if err != nil {
		return nil, err
	}

	err = r.db.
		Where("conversation_id = ?", conversationID).
		Order("created_at asc").
		Find(&messages).Error
	if err != nil {
		return nil, err
	}

	return &domain.ConversationMessagesResponse{
		ConversationID: conv.ID,
		Customer:       conv.Customer,
		Messages:       messages,
	}, nil
}

func (r *conversationRepository) MarkAsRead(conversationID uuid.UUID) error {

	return r.db.Model(&domain.Conversation{}).
		Where("id = ?", conversationID).
		Update("unread_count", 0).Error
}

func (r *conversationRepository) UpdateEscalated(
	conversationID uuid.UUID,
	escalated bool,
) error {

	return r.db.Model(&domain.Conversation{}).
		Where("id = ?", conversationID).
		Updates(map[string]interface{}{
			"escalated": escalated,
			"status":    "escalated",
		}).Error
}

func (r *conversationRepository) UpdateStatus(id uuid.UUID, status string) error {

	return r.db.
		Model(&domain.Conversation{}).
		Where("id = ?", id).
		Update("status", status).
		Error
}