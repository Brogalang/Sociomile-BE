package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"sociomile/internal/domain"
	"sociomile/internal/repository"
)

type EventService interface {
	Publish(event string, entity string, entityID uuid.UUID) error
}

type eventService struct {
	repo  repository.ActivityRepository
	redis *redis.Client
}

func NewEventService(repo repository.ActivityRepository, redis *redis.Client) EventService {
	return &eventService{
		repo:  repo,
		redis: redis,
	}
}

func (s *eventService) Publish(event string, entity string, entityID uuid.UUID) error {

	log := domain.ActivityLog{
		ID:        uuid.New(),
		Entity:    entity,
		EntityID:  entityID,
		Event:     event,
		CreatedAt: time.Now(),
	}

	// save activity log
	if err := s.repo.Create(&log); err != nil {
		return err
	}

	payload, _ := json.Marshal(log)

	// publish async event
	return s.redis.Publish(
		context.Background(),
		"sociomile.events",
		payload,
	).Err()
}