# Dual-Write

A hotel booking demo that prevents double-bookings using a **two-layer defense**: a Redis distributed lock (hot path) and a PostgreSQL unique constraint (guarantor).

## How it works

```
5 concurrent users book room 101 for Dec 25-27
          │
          ▼
   ┌──────────────────┐
   │  Redis SETNX     │  ← only 1 goroutine acquires the lock
   │  lock:room:1     │     rest get "room is being booked"
   └──────┬───────────┘
          │
          ▼
   ┌──────────────────┐
   │  DB Transaction  │
   │  ┌────────────┐  │
   │  │ SELECT COUNT│  │  overlap check: existing.check_in < new.check_out
   │  │            │  │  AND existing.check_out > new.check_in
   │  └────────────┘  │
   │  ┌────────────┐  │
   │  │   INSERT   │  │  unique(room_id, check_in, check_out) enforces at DB level
   │  └────────────┘  │
   └──────┬───────────┘
          │
          ▼
   ┌──────────────────┐
   │  Redis Lua DEL   │  ← atomic release, token-gated
   └──────────────────┘
```

### Layer 1: Redis distributed lock

Each booking request tries `SETNX lock:room:<id>` with a 10s TTL and a UUID token. Only one succeeds; the rest get `ErrLockNotAcquired`. Release uses a Lua script that atomically checks the token before deleting — preventing accidental release of another request's lock.

### Layer 2: DB unique constraint

Even if the lock fails (expiry, network split), a composite unique index on `(room_id, check_in, check_out)` guarantees no duplicate bookings at the storage level. The transaction also does an explicit overlap check as a courtesy.

## Run it

```bash
docker compose up -d
go run ./cmd/migrate    # creates tables
go run ./cmd/main       # fires 5 concurrent bookings — only 1 succeeds
```

Expected output:
```
user 2 FAILED: room is being booked, try again
user 4 FAILED: room is being booked, try again
user 1 FAILED: room is being booked, try again
user 3 FAILED: room is being booked, try again
user 5 BOOKED successfully ✅

--- DB state ---
total bookings for room 1: 1 (expected: 1)
```

## Edge cases NOT covered

| Edge case | Problem | Fix |
|-----------|---------|-----|
| **Lock TTL expiry** | If the DB transaction takes >10s, the lock expires and a second request can sneak in before the first commits | Lock heartbeat (refresh TTL while working) or use `SET ... GET` with ttl extension |
| **Redis outage** | All bookings fail immediately — no degradation to DB-only locking | Circuit breaker with `SELECT ... FOR UPDATE` fallback |
| **Single Redis instance** | If Redis crashes, all locks are lost | Redis Sentinel/Cluster, or Redlock across multiple nodes |
| **Clock drift** | In multi-node Redis setups, clock skew between servers can break Redlock guarantees | Use monotonically increasing fencing tokens, not just TTLs |
| **No retry** | `ErrLockNotAcquired` is returned immediately with no retry | Exponential backoff with jitter |
| **No context timeout** | `ctx` is passed but has no deadline — a slow DB hangs forever | `context.WithTimeout` on the booking context |
| **Unfair locking** | No fairness — a starving request could lose to newer requests indefinitely | Queue-based lock (e.g., Redis list + BRPOPLPUSH) |
| **No cancellation/modification** | Once booked, there is no API to cancel or modify dates | Add cancellation flow with lock re-acquisition |
| **No input validation** | No check that `check_in < check_out` or dates aren't in the past | Validate before touching Redis or DB |
| **No auth** | `userID` is caller-supplied with no authentication | JWT/session middleware |
| **Schema drift** | GORM AutoMigrate never removes or alters columns — schema drifts over time | Versioned migrations (golang-migrate, goose) |
| **Module path** | `go.mod` uses `github.com/mnah05/dual-write` — change to your own fork if you clone this | `sed -i '' 's|mnah05|yourname|' go.mod` + update all `import` paths |
