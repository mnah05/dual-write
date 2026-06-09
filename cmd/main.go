package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/mnah05/dual-write/internal/db"
	"github.com/mnah05/dual-write/internal/models"
	hotel "github.com/mnah05/dual-write/internal/service"

	redisclient "github.com/redis/go-redis/v9"
)

func main() {
	dsn := "host=localhost user=dw password=dw dbname=dw port=5432 sslmode=disable"
	db.Connect(dsn)

	rdb := redisclient.NewClient(&redisclient.Options{
		Addr: "localhost:6379",
	})

	ctx := context.Background()

	//[1] seed a room if none exists
	db.DB.FirstOrCreate(&models.Room{RoomNumber: "101", RoomType: "double", Price: 150.0}, &models.Room{RoomNumber: "101"})

	var wg sync.WaitGroup

	checkIn := time.Date(2025, 12, 25, 0, 0, 0, 0, time.UTC)
	checkOut := time.Date(2025, 12, 27, 0, 0, 0, 0, time.UTC)

	//[2] fire 5 users trying to book the same room at the same time
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(userID int) {
			defer wg.Done()

			err := hotel.BookRoom(ctx, db.DB, rdb, 1, uint(userID), checkIn, checkOut)
			if err != nil {
				fmt.Printf("user %d FAILED: %s\n", userID, err)
			} else {
				fmt.Printf("user %d BOOKED successfully ✅\n", userID)
			}
		}(i)
	}

	wg.Wait()

	//[3] verify in DB — should be exactly 1 booking
	fmt.Println("\n--- DB state ---")
	var bookings []models.Booking
	db.DB.Where("room_id = ?", 1).Find(&bookings)
	fmt.Printf("total bookings for room 1: %d (expected: 1)\n", len(bookings))
}
