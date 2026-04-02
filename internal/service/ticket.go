package service

import (
	"errors"

	"github.com/google/uuid"

	"sociomile/internal/domain"
	"sociomile/internal/repository"
)

type TicketService interface {
	EscalateConversation(conversationID uuid.UUID, title string, description string, agentID uuid.UUID) error
	UpdateStatus(ticketID uuid.UUID, status string) error
	List() ([]domain.Ticket, error)
}

type ticketService struct {
	ticketRepo repository.TicketRepository
}

func NewTicketService(ticketRepo repository.TicketRepository) TicketService {
	return &ticketService{ticketRepo}
}

func (s *ticketService) EscalateConversation(
	conversationID uuid.UUID,
	title string,
	description string,
	agentID uuid.UUID,
) error {

	existing, err := s.ticketRepo.FindByConversationID(conversationID)

	if err == nil && existing != nil {
		return errors.New("ticket already exists for this conversation")
	}

	ticket := domain.Ticket{
		ID:             uuid.New(),
		ConversationID: conversationID,
		Title:          title,
		Description:    description,
		Status:         domain.TicketOpen,
		Priority:       domain.PriorityMedium,
		AssignedAgentID: &agentID,
	}

	return s.ticketRepo.Create(&ticket)
}

func (s *ticketService) UpdateStatus(ticketID uuid.UUID, status string) error {

	validStatus := map[string]bool{
		domain.TicketOpen:       true,
		domain.TicketInProgress: true,
		domain.TicketResolved:   true,
		domain.TicketClosed:     true,
	}

	if !validStatus[status] {
		return errors.New("invalid status")
	}

	return s.ticketRepo.UpdateStatus(ticketID, status)
}

func (s *ticketService) List() ([]domain.Ticket, error) {
	return s.ticketRepo.List()
}