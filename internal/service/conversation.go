package service

import (
	"context"
	"encoding/json"
	"sociomile/internal/domain"
	"sociomile/internal/repository"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type ConversationService interface {
	GetConversations(page int, limit int) ([]ConversationListItem, int64, error)
	SendMessage(conversationID string, agentID string, message string) error
	GetMessages(conversationID string) (*domain.ConversationMessagesResponse, error)
	MarkAsRead(conversationID string) error
	UpdateStatus(id string, status string) error
}

type conversationService struct {
	repo  repository.ConversationRepository
	userRepo repository.UserRepository
	redis *redis.Client
}

type ConversationListItem struct {
	ID            string `json:"id"`
	CustomerID    string `json:"customer_id"`
	CustomerName  string `json:"customer_name"`
	LastMessage   string `json:"last_message"`
	Status        string `json:"status"`
	LastMessageAt string `json:"last_message_at"`
	UnreadCount   int    `json:"unread_count"`
}

func NewConversationService(
	repo repository.ConversationRepository,
	userRepo repository.UserRepository,
	redis *redis.Client,
) ConversationService {
	return &conversationService{
		repo:  repo,
		userRepo: userRepo,
		redis: redis,
	}
}

func (s *conversationService) GetConversations(page int, limit int) ([]ConversationListItem, int64, error) {

	offset := (page - 1) * limit

	conversations, total, err := s.repo.GetConversations(offset, limit)
	if err != nil {
		return nil, 0, err
	}

	var result []ConversationListItem

	for _, c := range conversations {

		lastMessage := ""

		if len(c.Messages) > 0 {
			lastMessage = c.Messages[len(c.Messages)-1].Message
		}

		result = append(result, ConversationListItem{
			ID:            c.ID.String(),
			CustomerID:    c.Customer.ExternalID,
			CustomerName:  c.Customer.Name,
			LastMessage:   lastMessage,
			Status:        c.Status,
			LastMessageAt: c.LastMessageAt.String(),
			UnreadCount:   c.UnreadCount,
		})
	}

	return result, total, nil
}

func (s *conversationService) SendMessage(conversationID string, agentID string, message string) error {

	ctx := context.Background()

	id, err := uuid.Parse(conversationID)
	if err != nil {
		return err
	}

	agentUUID, err := uuid.Parse(agentID)
	if err != nil {
		return err
	}

	agent, err := s.userRepo.GetByID(agentUUID)
	if err != nil {
		return err
	}

	finalMessage := message

	if agent.MessageSignature != "" {

		if message != "" {
			finalMessage = message + "\n\n" + agent.MessageSignature
		} else {
			finalMessage = agent.MessageSignature
		}

	}

	msg := domain.Message{
		ID:             uuid.New(),
		ConversationID: id,
		SenderType:     "agent",
		Message:        finalMessage,
		CreatedAt:      time.Now(),
	}

	if err := s.repo.CreateMessage(&msg); err != nil {
		return err
	}

	if err := s.repo.UpdateLastMessage(id); err != nil {
		return err
	}

	cacheKey := "messages:" + conversationID
	s.redis.Del(ctx, cacheKey)

	go func() {

		payload, _ := json.Marshal(msg)

		s.redis.Publish(
			ctx,
			"conversation."+conversationID,
			payload,
		)

	}()

	return nil
}

func (s *conversationService) GetMessages(conversationID string) (*domain.ConversationMessagesResponse, error) {

	id, err := uuid.Parse(conversationID)
	if err != nil {
		return nil, err
	}

	return s.repo.GetMessages(id)
}

func (s *conversationService) MarkAsRead(conversationID string) error {

	ctx := context.Background()

	id, err := uuid.Parse(conversationID)
	if err != nil {
		return err
	}

	err = s.repo.MarkAsRead(id)

	if err == nil {

		// invalidate cache async
		go s.redis.Del(ctx, "conversations")

	}

	return err
}

func (s *conversationService) UpdateStatus(id string, status string) error {

	ctx := context.Background()

	uuidID, err := uuid.Parse(id)
	if err != nil {
		return err
	}

	err = s.repo.UpdateStatus(uuidID, status)
	if err != nil {
		return err
	}

	// async publish status update
	go func() {

		event := map[string]interface{}{
			"conversation_id": id,
			"status":          status,
		}

		payload, _ := json.Marshal(event)

		s.redis.Publish(
			ctx,
			"conversation.status",
			payload,
		)

	}()

	return nil
}