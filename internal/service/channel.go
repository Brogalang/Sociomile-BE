package service

import (
	"context"
	"errors"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"sociomile/internal/domain"
	"sociomile/internal/repository"
)

type ChannelService interface {
	ProcessWebhook(tenantID string, externalUserID string, name string, message string) error
	GetMessagesByExternalUser(externalUserID string) ([]domain.Message, error)
}

type channelService struct {
	repo repository.ChannelRepository
	rdb  *redis.Client
}

func NewChannelService(repo repository.ChannelRepository, rdb *redis.Client) ChannelService {
	return &channelService{
		repo: repo,
		rdb:  rdb,
	}
}

func (s *channelService) ProcessWebhook(tenantID string, externalUserID string, name string, message string) error {

	ctx := context.Background()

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
			Name:       name,
			CreatedAt:  time.Now(),
		}

		if err := s.repo.CreateCustomer(customer); err != nil {
			return err
		}

	} else if err != nil {
		return err
	}

	if customer.Name == "" && name != "" {
		customer.Name = name
		if err := s.repo.UpdateCustomer(customer); err != nil {
			return err
		}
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

	// jika conversation sudah closed buat baru
	if conversation.Status == "closed" {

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

	if err := s.repo.UpdateConversationAfterMessage(conversation.ID); err != nil {
		return err
	}

	// ==========================
	// REDIS CACHE INVALIDATION
	// ==========================

	cacheKey := "messages:" + conversation.ID.String()
	s.rdb.Del(ctx, cacheKey)

	// ==========================
	// ASYNC EVENT (PUBLISH)
	// ==========================

	event := map[string]interface{}{
		"type":           "message_received",
		"conversationId": conversation.ID,
		"customerId":     customer.ID,
		"messageId":      msg.ID,
		"message":        message,
		"createdAt":      msg.CreatedAt,
	}

	payload, _ := json.Marshal(event)

	s.rdb.Publish(ctx, "events", payload)

	return nil
}

func (s *channelService) GetMessagesByExternalUser(externalUserID string) ([]domain.Message, error) {

	ctx := context.Background()

	customer, err := s.repo.FindCustomerByExternalID(externalUserID)
	if err != nil {
		return nil, err
	}

	conversation, err := s.repo.FindConversationByCustomerID(customer.ID)
	if err != nil {
		return nil, err
	}

	cacheKey := "messages:" + conversation.ID.String()

	// ==========================
	// CHECK REDIS CACHE
	// ==========================

	val, err := s.rdb.Get(ctx, cacheKey).Result()
	if err == nil {

		var messages []domain.Message
		json.Unmarshal([]byte(val), &messages)

		return messages, nil
	}

	// ==========================
	// FETCH DB
	// ==========================

	messages, err := s.repo.GetMessagesByConversation(conversation.ID)
	if err != nil {
		return nil, err
	}

	data, _ := json.Marshal(messages)

	s.rdb.Set(ctx, cacheKey, data, time.Minute*5)

	return messages, nil
}