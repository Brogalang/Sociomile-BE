package migration

import (
	"sociomile/internal/domain"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {

	m := gormigrate.New(db, gormigrate.DefaultOptions, []*gormigrate.Migration{

		{
			ID: "001_create_tables",
			Migrate: func(tx *gorm.DB) error {

				return tx.AutoMigrate(
					&domain.Tenant{},
					&domain.User{},
					&domain.Customer{},
					&domain.Conversation{},
					&domain.Message{},
					&domain.Ticket{},
					&domain.ActivityLog{},
				)

			},
			Rollback: func(tx *gorm.DB) error {

				return tx.Migrator().DropTable(
					"tickets",
					"messages",
					"conversations",
					"customers",
					"users",
					"tenants",
					"activity_log",
				)

			},
		},
	})

	return m.Migrate()
}