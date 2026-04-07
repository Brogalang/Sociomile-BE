package repository

import (
	"sociomile/internal/domain"

	"gorm.io/gorm"
)

type ActivityRepository interface {
	Create(log *domain.ActivityLog) error
}

type activityRepository struct {
	db *gorm.DB
}

func NewActivityRepository(db *gorm.DB) ActivityRepository {
	return &activityRepository{
		db: db,
	}
}

func (r *activityRepository) Create(log *domain.ActivityLog) error {
	return r.db.Create(log).Error
}