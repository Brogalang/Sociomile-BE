package database

import (
	"log"
	"time"

	"sociomile/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func Seed(db *gorm.DB) {

	log.Println("Running seed...")

	tenantID := uuid.MustParse("7e5e8a65-0b50-4d7b-afb5-1a3e1ec3e5ff")

	agentID := uuid.MustParse("9fbdbda4-8fd7-46dc-9479-8ce20b3965e4")

	// ---------- CUSTOMERS ----------
	customers := []domain.Customer{
		{
			ID:         uuid.New(),
			TenantID:   tenantID,
			ExternalID: "cust_001",
			Name:       "Budi Santoso",
			CreatedAt:  time.Now(),
		},
		{
			ID:         uuid.New(),
			TenantID:   tenantID,
			ExternalID: "cust_002",
			Name:       "Siti Rahayu",
			CreatedAt:  time.Now(),
		},
		{
			ID:         uuid.New(),
			TenantID:   tenantID,
			ExternalID: "cust_003",
			Name:       "Ahmad Fauzi",
			CreatedAt:  time.Now(),
		},
	}

	db.Create(&customers)

	// ---------- CONVERSATIONS ----------
	conversations := []domain.Conversation{
		{
			ID:              uuid.New(),
			TenantID:        tenantID,
			CustomerID:      customers[0].ID,
			Status:          "open",
			AssignedAgentID: &agentID,
			LastMessageAt:   time.Now(),
			UnreadCount:     2,
			Escalated:       true,
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		},
		{
			ID:              uuid.New(),
			TenantID:        tenantID,
			CustomerID:      customers[1].ID,
			Status:          "closed",
			AssignedAgentID: &agentID,
			LastMessageAt:   time.Now(),
			UnreadCount:     0,
			Escalated:       false,
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		},
		{
			ID:              uuid.New(),
			TenantID:        tenantID,
			CustomerID:      customers[2].ID,
			Status:          "escalated",
			AssignedAgentID: &agentID,
			LastMessageAt:   time.Now(),
			UnreadCount:     1,
			Escalated:       true,
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		},
	}

	db.Create(&conversations)

	// ---------- TICKETS ----------
	tickets := []domain.Ticket{
		{
			ID:             uuid.New(),
			TenantID:       tenantID,
			ConversationID: conversations[0].ID,
			Title:          "Masalah Login",
			Description:    "Customer tidak bisa login ke aplikasi",
			Status:         "open",
			Priority:       "high",
			AssignedAgentID: &agentID,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		},
		{
			ID:             uuid.New(),
			TenantID:       tenantID,
			ConversationID: conversations[2].ID,
			Title:          "Error Dashboard",
			Description:    "Dashboard tidak menampilkan data",
			Status:         "in_progress",
			Priority:       "medium",
			AssignedAgentID: &agentID,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		},
	}

	db.Create(&tickets)

	log.Println("Seed finished 🚀")
}