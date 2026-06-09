package hotel

import (
	"context"
	"github.com/mnah05/dual-write/internal/models"
	"github.com/mnah05/dual-write/internal/redislock"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// lockTTL is the maximum time a lock can be held
// if the server crashes mid-booking, redis auto-expires it after 10s
const lockTTL = 10 * time.Second

func BookRoom(ctx context.Context,
	db *gorm.DB,
	rdb *redis.Client,
	roomID, userID uint,
	checkIn, checkOut time.Time) error {

	// [1] acquire the redis lock for this specific room
	// if another request is already booking this room, this returns an error immediately
	// token is a unique uuid — only the holder of this token can release the lock
	token, err := redislock.AcquireLock(ctx, rdb, roomID, lockTTL)
	if err != nil {
		return err
	}

	// [2] always release the lock when this function exits
	// defer ensures this runs even if the DB transaction panics or errors
	// ReleaseLock uses a lua script — it checks token before deleting so we never release someone else's lock
	defer func() {
		redislock.ReleaseLock(ctx, rdb, roomID, token)
	}()

	// [3] open a DB transaction — check + insert must be atomic
	// if insert fails, the overlap check is also rolled back, no partial state left behind
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		// [4] check if any existing booking overlaps with the requested dates
		// overlap condition: existing.check_in < new.check_out AND existing.check_out > new.check_in
		// this catches all cases — partial overlap, full overlap, one booking containing the other
		var count int64
		tx.Model(&models.Booking{}).
			Where(`room_id = ? AND check_in < ? AND check_out > ?`,
				roomID, checkOut, checkIn).
			Count(&count)

		// [5] if count > 0, room is already booked for these dates — abort
		if count > 0 {
			return errors.New("room not available for these dates")
		}

		// [6] no overlap found — safe to create the booking
		booking := models.Booking{
			RoomID:   roomID,
			UserID:   userID,
			CheckIn:  checkIn,
			CheckOut: checkOut,
			Status:   "confirmed",
		}

		// [7] insert the booking — if this fails (e.g. DB constraint), transaction rolls back
		if err := tx.Create(&booking).Error; err != nil {
			return fmt.Errorf("failed to create booking: %w", err)
		}

		// [8] commit — booking is now permanent in the DB
		return nil
	})
}
