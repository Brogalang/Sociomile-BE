package repository

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"sociomile/internal/domain"
)

type ChannelRepository interface {
	FindCustomer(tenantID uuid.UUID, externalID string) (*domain.Customer, error)
	CreateCustomer(customer *domain.Customer) error

	FindConversation(tenantID uuid.UUID, customerID uuid.UUID) (*domain.Conversation, error)
	CreateConversation(conversation *domain.Conversation) error

	CreateMessage(message *domain.Message) error
	UpdateConversationAfterMessage(conversationID uuid.UUID) error
}

type channelRepository struct {
	db *gorm.DB
}

func NewChannelRepository(db *gorm.DB) ChannelRepository {
	return &channelRepository{db}
}

func (r *channelRepository) FindCustomer(tenantID uuid.UUID, externalID string) (*domain.Customer, error) {

	var customer domain.Customer

	err := r.db.
		Where("tenant_id = ? AND external_id = ?", tenantID, externalID).
		First(&customer).Error

	return &customer, err
}

func (r *channelRepository) CreateCustomer(customer *domain.Customer) error {
	return r.db.Create(customer).Error
}

func (r *channelRepository) FindConversation(tenantID uuid.UUID, customerID uuid.UUID) (*domain.Conversation, error) {

	var conversation domain.Conversation

	err := r.db.
		Where("tenant_id = ? AND customer_id = ?", tenantID, customerID).
		First(&conversation).Error

	return &conversation, err
}

func (r *channelRepository) CreateConversation(conversation *domain.Conversation) error {
	return r.db.Create(conversation).Error
}

func (r *channelRepository) CreateMessage(message *domain.Message) error {
	return r.db.Create(message).Error
}

func (r *channelRepository) UpdateConversationAfterMessage(conversationID uuid.UUID) error {

	return r.db.Model(&domain.Conversation{}).
		Where("id = ?", conversationID).
		Updates(map[string]interface{}{
			"last_message_at": time.Now(),
			"unread_count":    gorm.Expr("unread_count + 1"),
		}).Error
}