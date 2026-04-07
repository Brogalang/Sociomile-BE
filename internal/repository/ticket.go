package repository

import (
	"sociomile/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TicketRepository interface {
	Create(ticket *domain.Ticket) error
	FindByConversationID(conversationID uuid.UUID) (*domain.Ticket, error)
	GetTenantIDByConversation(conversationID uuid.UUID) (uuid.UUID, error)
	UpdateStatus(ticketID uuid.UUID, status string) error
	List() ([]domain.Ticket, error)
	GetByID(id uuid.UUID) (*domain.Ticket, error)
}

type ticketRepository struct {
	db *gorm.DB
}

func NewTicketRepository(db *gorm.DB) TicketRepository {
	return &ticketRepository{db}
}

func (r *ticketRepository) Create(ticket *domain.Ticket) error {
	return r.db.Create(ticket).Error
}

func (r *ticketRepository) FindByConversationID(conversationID uuid.UUID) (*domain.Ticket, error) {

	var ticket domain.Ticket

	err := r.db.
		Where("conversation_id = ?", conversationID).
		First(&ticket).Error

	if err != nil {
		return nil, err
	}

	return &ticket, nil
}

func (r *ticketRepository) UpdateStatus(ticketID uuid.UUID, status string) error {

	return r.db.
		Model(&domain.Ticket{}).
		Where("id = ?", ticketID).
		Update("status", status).Error
}

func (r *ticketRepository) List() ([]domain.Ticket, error) {

	var tickets []domain.Ticket

	err := r.db.
		Preload("Conversation").
		Preload("Conversation.Customer").
		Find(&tickets).Error

	return tickets, err
}

func (r *ticketRepository) GetByID(id uuid.UUID) (*domain.Ticket, error) {

	var ticket domain.Ticket

	err := r.db.
		Preload("Conversation").
		Preload("Conversation.Customer").
		First(&ticket, "id = ?", id).Error

	if err != nil {
		return nil, err
	}

	return &ticket, nil
}

func (r *ticketRepository) GetTenantIDByConversation(conversationID uuid.UUID) (uuid.UUID, error) {

	var result struct {
		TenantID uuid.UUID
	}

	err := r.db.
		Table("customers").
		Select("customers.tenant_id").
		Joins("JOIN conversations ON conversations.customer_id = customers.id").
		Where("conversations.id = ?", conversationID).
		Scan(&result).Error

	if err != nil {
		return uuid.Nil, err
	}

	return result.TenantID, nil
}