package redislock

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// [1] sentinel error returned when lock is already held by another request
var ErrLockNotAcquired = errors.New("room is being booked, try again")

// [2] lua script for atomic lock release
// GET + DEL as two separate redis commands would be a race condition
// another request could sneak in between GET and DEL and delete their lock instead
// lua scripts run atomically in redis — nothing can interrupt them
var releaseLua = redis.NewScript(`
	if redis.call("GET", KEYS[1]) == ARGV[1] then
		return redis.call("DEL", KEYS[1])
	else
		return 0
	end
`)

// AcquireLock tries to grab a distributed lock for a specific room
func AcquireLock(ctx context.Context, rdb *redis.Client, roomID uint, ttl time.Duration) (string, error) {

	// [3] lock key is room-scoped — room 1 and room 2 have independent locks
	// two users booking different rooms never block each other
	key := fmt.Sprintf("lock:room:%d", roomID)

	// [4] unique token per request this is how we prove ownership
	token := uuid.New().String()

	// [5] SetNX = SET if Not eXists
	// if key already exists (another request holds the lock), this returns false
	ok, err := rdb.SetNX(ctx, key, token, ttl).Result()
	if err != nil {
		return "", err
	}

	// [6] lock not acquired — someone else is booking this room right now
	if !ok {
		return "", ErrLockNotAcquired
	}

	// [7] lock acquired — return token so the caller can release it later
	return token, nil
}

// ReleaseLock releases the lock only if the token matches
func ReleaseLock(ctx context.Context, rdb *redis.Client, roomID uint, token string) error {

	// [8] same key format as AcquireLock — must match exactly
	key := fmt.Sprintf("lock:room:%d", roomID)

	// [9] run the lua script — passes key and token as arguments
	// if token doesn't match (e.g. lock expired and re-acquired by someone else), script returns 0 and does nothing
	// this prevents us from accidentally releasing another request's lock
	return releaseLua.Run(ctx, rdb, []string{key}, token).Err()
}
