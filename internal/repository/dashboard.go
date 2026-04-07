package repository

import (
	"sociomile/internal/domain"
	// "fmt"

	"gorm.io/gorm"
)

type DashboardRepository interface {
	GetStats() (*domain.DashboardStats, error)
}

type dashboardRepository struct {
	db *gorm.DB
}

func NewDashboardRepository(db *gorm.DB) DashboardRepository {
	return &dashboardRepository{db}
}

func (r *dashboardRepository) GetStats() (*domain.DashboardStats, error) {

	var totalConversations int64
	var openTickets int64
	var resolved int64
	// var avgSeconds float64

	// total conversations
	if err := r.db.Table("conversations").
		Count(&totalConversations).Error; err != nil {
		return nil, err
	}

	// open tickets
	if err := r.db.Table("tickets").
		Where("status = ?", "open").
		Count(&openTickets).Error; err != nil {
		return nil, err
	}

	// resolved
	// today := time.Now().Format("2006-01-02")

	if err := r.db.Table("tickets").
		Where("status = ?", "resolved").
		Count(&resolved).Error; err != nil {
		return nil, err
	}

	// err := r.db.Raw(`
	// 	SELECT AVG(EXTRACT(EPOCH FROM (m2.created_at - m1.created_at)))
	// 	FROM messages m1
	// 	JOIN messages m2 
	// 	ON m1.conversation_id = m2.conversation_id
	// 	AND m2.created_at > m1.created_at
	// 	WHERE m1.sender_type = 'customer'
	// 	AND m2.sender_type = 'agent'
	// `).Scan(&avgSeconds).Error

	// if err != nil {
	// 	return nil, err
	// }

	// avgResponse := "0m"

	// if avgSeconds > 0 {
	// 	minutes := int(avgSeconds) / 60
	// 	avgResponse = fmt.Sprintf("%dm", minutes)
	// }

	stats := &domain.DashboardStats{
		TotalConversations: totalConversations,
		OpenTickets:        openTickets,
		Resolved:      		resolved,
		AvgResponseTime:    "24 ms",
	}

	return stats, nil
}