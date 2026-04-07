package service

import (
	"context"
	"encoding/json"
	"sociomile/internal/domain"
	"sociomile/internal/repository"
	"time"

	"github.com/redis/go-redis/v9"
)

type DashboardService interface {
	GetStats() (*domain.DashboardStats, error)
}

type dashboardService struct {
	repo  repository.DashboardRepository
	redis *redis.Client
}

func NewDashboardService(repo repository.DashboardRepository, redis *redis.Client) DashboardService {
	return &dashboardService{
		repo:  repo,
		redis: redis,
	}
}

func (s *dashboardService) GetStats() (*domain.DashboardStats, error) {

	ctx := context.Background()
	cacheKey := "dashboard:stats"

	// check cache
	val, err := s.redis.Get(ctx, cacheKey).Result()

	if err == nil {
		var stats domain.DashboardStats
		json.Unmarshal([]byte(val), &stats)
		return &stats, nil
	}

	// get from DB
	stats, err := s.repo.GetStats()
	if err != nil {
		return nil, err
	}

	// save to redis
	bytes, _ := json.Marshal(stats)
	s.redis.Set(ctx, cacheKey, bytes, time.Second*30)

	return stats, nil
}