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
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			ID:           uuid.New(),
			TenantID:     tenant.ID,
			Email:        "agent.satu@socio.com",
			PasswordHash: hashPassword("123456"),
			Role:         "agent",
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			ID:           uuid.New(),
			TenantID:     tenant.ID,
			Email:        "agent.dua@socio.com",
			PasswordHash: hashPassword("123456"),
			Role:         "agent",
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			ID:           uuid.New(),
			TenantID:     tenant.ID,
			Email:        "developer.satu@socio.com",
			PasswordHash: hashPassword("123456"),
			Role:         "developer",
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			ID:           uuid.New(),
			TenantID:     tenant.ID,
			Email:        "developer.dua@socio.com",
			PasswordHash: hashPassword("123456"),
			Role:         "developer",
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

	log.Println("Seed finished")
}