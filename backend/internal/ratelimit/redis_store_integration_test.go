package ratelimit

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestRedisStoreRepairsExpiryAfterPermissionFailure(t *testing.T) {
	addr := os.Getenv("GATEWAY_TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("set GATEWAY_TEST_REDIS_ADDR to a disposable Redis server")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	admin := redis.NewClient(&redis.Options{Addr: addr})
	if err := admin.Ping(ctx).Err(); err != nil {
		t.Fatalf("ping test Redis: %v", err)
	}
	t.Cleanup(func() { _ = admin.Close() })

	username := fmt.Sprintf("verification-%d", time.Now().UnixNano())
	password := fmt.Sprintf("synthetic-%d", time.Now().UnixNano())
	if err := admin.Do(ctx, "ACL", "SETUSER", username, "reset", "on", ">"+password, "~rl:*", "+ping", "+eval", "+incr", "+pttl").Err(); err != nil {
		t.Fatalf("create restricted Redis user: %v", err)
	}
	t.Cleanup(func() { _ = admin.Do(context.Background(), "ACL", "DELUSER", username).Err() })

	limited := redis.NewClient(&redis.Options{Addr: addr, Username: username, Password: password})
	t.Cleanup(func() { _ = limited.Close() })
	if err := limited.Ping(ctx).Err(); err != nil {
		t.Fatalf("ping as restricted Redis user: %v", err)
	}

	tenantID := time.Now().UnixNano()
	route := fmt.Sprintf("GET:/verification/%d", tenantID)
	windowStart := time.Now().UTC().Truncate(time.Minute)
	key := rateLimitKey(tenantID, route, windowStart)
	t.Cleanup(func() { _ = admin.Del(context.Background(), key).Err() })

	store := NewRedisStore(limited)
	if _, err := store.Increment(ctx, tenantID, route, windowStart, time.Minute); err == nil {
		t.Fatal("increment succeeded without permission to set key expiry")
	}
	value, err := admin.Get(ctx, key).Int64()
	if err != nil {
		t.Fatalf("read partially incremented counter: %v", err)
	}
	ttlMilliseconds, err := admin.Do(ctx, "PTTL", key).Int64()
	if err != nil {
		t.Fatalf("read counter TTL: %v", err)
	}
	if value != 1 || ttlMilliseconds != -1 {
		t.Fatalf("partial failure state: value=%d ttl_ms=%d, want value=1 without expiry", value, ttlMilliseconds)
	}

	if err := admin.Do(ctx, "ACL", "SETUSER", username, "+pexpire").Err(); err != nil {
		t.Fatalf("restore expiry permission: %v", err)
	}
	count, err := store.Increment(ctx, tenantID, route, windowStart, time.Minute)
	if err != nil {
		t.Fatalf("retry increment after restoring permission: %v", err)
	}
	if count != 2 {
		t.Fatalf("counter = %d after retry, want 2", count)
	}
	ttlMilliseconds, err = admin.Do(ctx, "PTTL", key).Int64()
	if err != nil {
		t.Fatalf("read repaired TTL: %v", err)
	}
	if ttlMilliseconds <= 0 || ttlMilliseconds > (time.Minute+5*time.Second).Milliseconds() {
		t.Fatalf("repaired TTL = %dms, want positive and no more than 1m5s", ttlMilliseconds)
	}
}

func TestRedisStoreCountersRemainTenantScoped(t *testing.T) {
	addr := os.Getenv("GATEWAY_TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("set GATEWAY_TEST_REDIS_ADDR to a disposable Redis server")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client := redis.NewClient(&redis.Options{Addr: addr})
	if err := client.Ping(ctx).Err(); err != nil {
		t.Fatalf("ping test Redis: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })

	tenantA := time.Now().UnixNano()
	tenantB := tenantA + 1
	route := "GET:/integration/tenant-isolation"
	windowStart := time.Now().UTC().Truncate(time.Minute)
	keyA := rateLimitKey(tenantA, route, windowStart)
	keyB := rateLimitKey(tenantB, route, windowStart)
	t.Cleanup(func() { _ = client.Del(context.Background(), keyA, keyB).Err() })
	store := NewRedisStore(client)

	countA1, err := store.Increment(ctx, tenantA, route, windowStart, time.Minute)
	if err != nil {
		t.Fatalf("increment tenant A: %v", err)
	}
	countB1, err := store.Increment(ctx, tenantB, route, windowStart, time.Minute)
	if err != nil {
		t.Fatalf("increment tenant B: %v", err)
	}
	countA2, err := store.Increment(ctx, tenantA, route, windowStart, time.Minute)
	if err != nil {
		t.Fatalf("increment tenant A again: %v", err)
	}

	if countA1 != 1 || countB1 != 1 || countA2 != 2 {
		t.Fatalf("tenant counters: A1=%d B1=%d A2=%d, want 1, 1, 2", countA1, countB1, countA2)
	}
}
