package db

import (
	"github.com/mnah05/dual-write/internal/models"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect(dsn string) {
	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect to db:", err)
	}

	// auto migrate
	DB.AutoMigrate(&models.Room{}, &models.Booking{})
}
