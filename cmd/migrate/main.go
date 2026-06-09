package main

import (
	"fmt"
	"log"
	"os"

	"github.com/mnah05/dual-write/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost user=dw password=dw dbname=dw port=5432 sslmode=disable"
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}

	if err := models.AutoMigrate(db); err != nil {
		log.Fatalf("failed to migrate: %v", err)
	}

	fmt.Println("migration completed")
}
