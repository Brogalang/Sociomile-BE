package service

import (
	"errors"

	"github.com/google/uuid"

	"sociomile/internal/domain"
	"sociomile/internal/repository"
)

type TicketService interface {
	EscalateConversation(conversationID uuid.UUID, title string, description string, agentID uuid.UUID) error
	UpdateStatus(ticketID uuid.UUID, status string, role string) error
	List() ([]domain.Ticket, error)
}

type ticketService struct {
	ticketRepo       repository.TicketRepository
	conversationRepo repository.ConversationRepository
	eventService     EventService
}

func NewTicketService(
	ticketRepo repository.TicketRepository,
	conversationRepo repository.ConversationRepository,
	eventService EventService,
) TicketService {
	return &ticketService{
		ticketRepo:       ticketRepo,
		conversationRepo: conversationRepo,
		eventService:     eventService,
	}
}

func (s *ticketService) EscalateConversation(
	conversationID uuid.UUID,
	title string,
	description string,
	agentID uuid.UUID,
) error {

	existing, _ := s.ticketRepo.FindByConversationID(conversationID)
	if existing != nil {
		return errors.New("ticket already exists for this conversation")
	}

	tenantID, err := s.ticketRepo.GetTenantIDByConversation(conversationID)
	if err != nil {
		return err
	}

	ticket := domain.Ticket{
		ID:              uuid.New(),
		ConversationID:  conversationID,
		TenantID:        tenantID,
		Title:           title,
		Description:     description,
		Status:          domain.TicketOpen,
		Priority:        domain.PriorityMedium,
		AssignedAgentID: &agentID,
	}

	err = s.ticketRepo.Create(&ticket)
	if err != nil {
		return err
	}

	err = s.conversationRepo.UpdateEscalated(conversationID, true)
	if err != nil {
		return err
	}

	s.eventService.Publish(
		"ticket_created",
		"ticket",
		ticket.ID,
	)

	return nil
}

func (s *ticketService) UpdateStatus(ticketID uuid.UUID, status string, role string) error {

	validStatus := map[string]bool{
		domain.TicketOpen:       true,
		domain.TicketInProgress: true,
		domain.TicketResolved:   true,
		domain.TicketClosed:     true,
	}

	if !validStatus[status] {
		return errors.New("invalid status")
	}

	ticket, err := s.ticketRepo.GetByID(ticketID)
	if err != nil {
		return err
	}

	switch role {

	case "admin":
		err = s.ticketRepo.UpdateStatus(ticketID, status)

	case "developer":

		if ticket.Status == domain.TicketClosed {
			return errors.New("closed ticket cannot be reopened by developer")
		}

		if status != domain.TicketInProgress && status != domain.TicketResolved {
			return errors.New("developer can only set in_progress or resolved")
		}

		err = s.ticketRepo.UpdateStatus(ticketID, status)

	case "agent":

		if status != domain.TicketClosed && status != domain.TicketOpen {
			return errors.New("agent can only close or reopen ticket")
		}

		err = s.ticketRepo.UpdateStatus(ticketID, status)

	default:
		return errors.New("unauthorized role")
	}

	if err != nil {
		return err
	}
	s.eventService.Publish(
		"ticket_status_updated",
		"ticket",
		ticketID,
	)

	return nil
}

func (s *ticketService) List() ([]domain.Ticket, error) {
	return s.ticketRepo.List()
}