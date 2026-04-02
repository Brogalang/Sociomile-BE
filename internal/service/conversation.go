package service

import (
	"sociomile/internal/domain"
	"sociomile/internal/repository"
	"time"

	"github.com/google/uuid"
)

type ConversationService interface {
	GetConversations(page int, limit int) ([]ConversationListItem, int64, error)
	SendMessage(conversationID string, message string) error
	GetMessages(conversationID string) ([]domain.Message, error)
	MarkAsRead(conversationID string) error
}

type conversationService struct {
	repo repository.ConversationRepository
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

func NewConversationService(repo repository.ConversationRepository) ConversationService {
	return &conversationService{repo: repo}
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
			CustomerID:    c.CustomerID.String(),
			CustomerName:  c.Customer.ExternalID,
			LastMessage:   lastMessage,
			Status:        c.Status,
			LastMessageAt: c.LastMessageAt.String(),
			UnreadCount:   c.UnreadCount,
		})
	}

	return result, total, nil
}

func (s *conversationService) SendMessage(conversationID string, message string) error {

	id, err := uuid.Parse(conversationID)
	if err != nil {
		return err
	}

	msg := domain.Message{
		ID:             uuid.New(),
		ConversationID: id,
		SenderType:     "agent",
		Message:        message,
		CreatedAt:      time.Now(),
	}

	if err := s.repo.CreateMessage(&msg); err != nil {
		return err
	}

	return s.repo.UpdateLastMessage(id)
}

func (s *conversationService) GetMessages(conversationID string) ([]domain.Message, error) {

	id, err := uuid.Parse(conversationID)
	if err != nil {
		return nil, err
	}

	return s.repo.GetMessages(id)
}

func (s *conversationService) MarkAsRead(conversationID string) error {

	id, err := uuid.Parse(conversationID)
	if err != nil {
		return err
	}

	return s.repo.MarkAsRead(id)
}