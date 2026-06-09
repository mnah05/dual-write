package models

import (
	"time"

	"gorm.io/gorm"
)

type Room struct {
	ID         uint    `json:"id" gorm:"primaryKey;autoIncrement"`
	RoomNumber string  `json:"room_number" gorm:"uniqueIndex;not null"`
	RoomType   string  `json:"room_type"`
	Price      float64 `json:"price"`
}

type Booking struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	RoomID    uint      `json:"room_id" gorm:"not null;index"`
	UserID    uint      `json:"user_id" gorm:"not null;index"`
	CheckIn   time.Time `json:"check_in" gorm:"not null"`
	CheckOut  time.Time `json:"check_out" gorm:"not null"`
	Status    string    `json:"status" gorm:"default:confirmed"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`

	Room Room `gorm:"foreignKey:RoomID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&Room{}, &Booking{})
}
