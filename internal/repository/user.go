package repository

import (
	"sociomile/internal/domain"
	"github.com/google/uuid"

	"gorm.io/gorm"
)

type UserRepository interface {
	Create(user domain.User) error
	FindByEmail(email string) (*domain.User, error)
	GetAgents() ([]domain.User, error)
	GetByID(id uuid.UUID) (*domain.User, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db}
}

func (r *userRepository) Create(user domain.User) error {
	return r.db.Create(&user).Error
}

func (r *userRepository) FindByEmail(email string) (*domain.User, error) {

	var user domain.User

	err := r.db.
		Where("email = ?", email).
		First(&user).
		Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) GetAgents() ([]domain.User, error) {
	var users []domain.User

	err := r.db.
		Select("id, email, role").
		Where("role = ?", "developer").
		Find(&users).Error

	return users, err
}

func (r *userRepository) GetByID(id uuid.UUID) (*domain.User, error) {

	var user domain.User

	if err := r.db.First(&user, "id = ?", id).Error; err != nil {
		return nil, err
	}

	return &user, nil
}