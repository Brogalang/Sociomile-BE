package service

import (
	"sociomile/internal/domain"
	"sociomile/internal/repository"
)

type UserService interface {
	GetAgents() ([]domain.User, error)
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{
		userRepo: userRepo,
	}
}

func (s *userService) GetAgents() ([]domain.User, error) {
	return s.userRepo.GetAgents()
}