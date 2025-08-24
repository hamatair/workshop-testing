package database

import (
	"log"
	"ws-testing/integration-test/internal/entity"

	"gorm.io/gorm"
)

func Migration(db *gorm.DB) {
	db.Migrator().DropTable(
		&entity.User{},
	)

	if err := db.AutoMigrate(
		&entity.User{},
	); err != nil {
		log.Fatalf("failed migration db: %v", err)
	}
}
