package database

import (
	"log"
	"time"

	"sociomile/internal/domain"

	"golang.org/x/crypto/bcrypt"
	"github.com/google/uuid"
	"gorm.io/gorm"
)
func hashPassword(password string) string {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	return string(hash)
}

func Seed(db *gorm.DB) {

	log.Println("Running seed...")

	// ---------- TENANT ----------
	tenant := domain.Tenant{
		ID:        uuid.New(),
		Name:      "Public Customer",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	db.FirstOrCreate(&tenant, domain.Tenant{
		Name: "Public Customer",
	})

	// ---------- USERS ----------
	users := []domain.User{
		{
			ID:           uuid.New(),
			TenantID:     tenant.ID,
			Email:        "admin@socio.com",
			PasswordHash: hashPassword("123456"),
			Role:         "admin",
			MessageSignature: "Admin Satu",
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			ID:           uuid.New(),
			TenantID:     tenant.ID,
			Email:        "agent.satu@socio.com",
			PasswordHash: hashPassword("123456"),
			Role:         "agent",
			MessageSignature: "Agent Satu",
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			ID:           uuid.New(),
			TenantID:     tenant.ID,
			Email:        "agent.dua@socio.com",
			PasswordHash: hashPassword("123456"),
			Role:         "agent",
			MessageSignature: "Agent Dua",
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			ID:           uuid.New(),
			TenantID:     tenant.ID,
			Email:        "developer.satu@socio.com",
			PasswordHash: hashPassword("123456"),
			Role:         "developer",
			MessageSignature: "Developer Satu",
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			ID:           uuid.New(),
			TenantID:     tenant.ID,
			Email:        "developer.dua@socio.com",
			PasswordHash: hashPassword("123456"),
			Role:         "developer",
			MessageSignature: "Developer Dua",
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
	}

	for _, user := range users {

		var existing domain.User

		err := db.Where("email = ?", user.Email).First(&existing).Error

		if err == gorm.ErrRecordNotFound {
			db.Create(&user)
		}
	}

	customer := domain.Customer{
		ID:        uuid.New(),
		TenantID:  tenant.ID,
		Name:      "Budi Santoso",
		ExternalID:     "628123456789",
		CreatedAt: time.Now(),
	}

	var existingCustomer domain.Customer

	err := db.Where("external_id = ?", customer.ExternalID).First(&existingCustomer).Error
	if err == gorm.ErrRecordNotFound {
		db.Create(&customer)
	} else {
		customer = existingCustomer
	}

	// ambil agent untuk assigned agent
	var agent domain.User
	db.Where("email = ?", "agent.satu@socio.com").First(&agent)

	// ---------- CONVERSATION ----------
	conversation := domain.Conversation{
		ID:              uuid.New(),
		TenantID:        tenant.ID,
		CustomerID:      customer.ID,
		Status:          "open",
		AssignedAgentID: &agent.ID,
		LastMessageAt:   time.Now(),
		UnreadCount:     1,
		Escalated:       false,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	var existingConversation domain.Conversation

	err = db.Where("id = ?", customer.ID).First(&existingConversation).Error
	if err == gorm.ErrRecordNotFound {
		db.Create(&conversation)
	} else {
		conversation = existingConversation
	}

	log.Println("Seed finished")
}