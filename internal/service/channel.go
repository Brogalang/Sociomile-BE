package service

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"sociomile/internal/domain"
	"sociomile/internal/repository"
)

type ChannelService interface {
	ProcessWebhook(tenantID string, externalUserID string, message string) error
	GetMessagesByExternalUser(externalUserID string) ([]domain.Message, error)
}

type channelService struct {
	repo repository.ChannelRepository
}

func NewChannelService(repo repository.ChannelRepository) ChannelService {
	return &channelService{
		repo: repo,
	}
}

func (s *channelService) ProcessWebhook(tenantID string, externalUserID string, message string) error {

	tID, err := uuid.Parse(tenantID)
	if err != nil {
		return err
	}

	customer, err := s.repo.FindCustomer(tID, externalUserID)

	if errors.Is(err, gorm.ErrRecordNotFound) {

		customer = &domain.Customer{
			ID:         uuid.New(),
			TenantID:   tID,
			ExternalID: externalUserID,
			CreatedAt:  time.Now(),
		}

		if err := s.repo.CreateCustomer(customer); err != nil {
			return err
		}

	} else if err != nil {
		return err
	}

	conversation, err := s.repo.FindConversation(tID, customer.ID)

	if errors.Is(err, gorm.ErrRecordNotFound) {

		conversation = &domain.Conversation{
			ID:            uuid.New(),
			TenantID:      tID,
			CustomerID:    customer.ID,
			Status:        "open",
			LastMessageAt: time.Now(),
			UnreadCount:   0,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}

		if err := s.repo.CreateConversation(conversation); err != nil {
			return err
		}

	} else if err != nil {
		return err
	}

	msg := &domain.Message{
		ID:             uuid.New(),
		ConversationID: conversation.ID,
		SenderType:     "customer",
		Message:        message,
		CreatedAt:      time.Now(),
	}

	if err := s.repo.CreateMessage(msg); err != nil {
		return err
	}

	return s.repo.UpdateConversationAfterMessage(conversation.ID)
}

func (s *channelService) GetMessagesByExternalUser(externalUserID string) ([]domain.Message, error) {

	customer, err := s.repo.FindCustomerByExternalID(externalUserID)
	if err != nil {
		return nil, err
	}

	conversation, err := s.repo.FindConversationByCustomerID(customer.ID)
	if err != nil {
		return nil, err
	}

	return s.repo.GetMessagesByConversation(conversation.ID)
}