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
	UpdateCustomer(customer *domain.Customer) error

	FindConversation(tenantID uuid.UUID, customerID uuid.UUID) (*domain.Conversation, error)
	CreateConversation(conversation *domain.Conversation) error

	CreateMessage(message *domain.Message) error
	UpdateConversationAfterMessage(conversationID uuid.UUID) error

	FindCustomerByExternalID(externalID string) (*domain.Customer, error)
	FindConversationByCustomerID(customerID uuid.UUID) (*domain.Conversation, error)
	GetMessagesByConversation(conversationID uuid.UUID) ([]domain.Message, error)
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

func (r *channelRepository) UpdateCustomer(customer *domain.Customer) error {
	return r.db.Save(customer).Error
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

func (r *channelRepository) FindCustomerByExternalID(externalID string) (*domain.Customer, error) {

	var customer domain.Customer

	err := r.db.
		Where("external_id = ?", externalID).
		First(&customer).Error

	return &customer, err
}

func (r *channelRepository) FindConversationByCustomerID(customerID uuid.UUID) (*domain.Conversation, error) {

	var conversation domain.Conversation

	err := r.db.
		Where("customer_id = ?", customerID).
		First(&conversation).Error

	return &conversation, err
}

func (r *channelRepository) GetMessagesByConversation(conversationID uuid.UUID) ([]domain.Message, error) {

	var messages []domain.Message

	err := r.db.
		Where("conversation_id = ?", conversationID).
		Order("created_at asc").
		Find(&messages).Error

	return messages, err
}