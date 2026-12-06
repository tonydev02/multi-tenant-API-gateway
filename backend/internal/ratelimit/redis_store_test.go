package ratelimit

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

type fakeRedisClient struct {
	lastScript string
	lastKey    string
	lastTTL    time.Duration
	value      int64
	incrErr    error
	expireErr  error
	evalCalls  int
	ttlSet     bool
}

func (f *fakeRedisClient) Eval(ctx context.Context, script string, keys []string, args ...interface{}) *redis.Cmd {
	cmd := redis.NewCmd(ctx)
	f.evalCalls++
	if f.incrErr != nil {
		cmd.SetErr(f.incrErr)
		return cmd
	}
	if len(keys) != 1 || len(args) != 1 {
		cmd.SetErr(errors.New("unexpected eval arguments"))
		return cmd
	}
	f.lastScript = script
	f.lastKey = keys[0]
	f.value++
	if !f.ttlSet {
		if f.expireErr != nil {
			cmd.SetErr(f.expireErr)
			return cmd
		}
		ttlMilliseconds, ok := args[0].(int64)
		if !ok {
			cmd.SetErr(errors.New("expiry argument is not milliseconds"))
			return cmd
		}
		f.lastTTL = time.Duration(ttlMilliseconds) * time.Millisecond
		f.ttlSet = true
	}
	cmd.SetVal(f.value)
	return cmd
}

func TestRedisStoreIncrementSetsExpiry(t *testing.T) {
	fake := &fakeRedisClient{}
	store := NewRedisStore(fake)

	count, err := store.Increment(context.Background(), 12, "GET:/api/admin/me", time.Unix(120, 0), time.Minute)
	if err != nil {
		t.Fatalf("increment: %v", err)
	}
	if count != 1 {
		t.Fatalf("count = %d, want 1", count)
	}
	if fake.lastKey != "rl:12:GET::api:admin:me:120" {
		t.Fatalf("key = %q, want tenant-scoped rate-limit key", fake.lastKey)
	}
	if fake.lastTTL != time.Minute+5*time.Second || !fake.ttlSet {
		t.Fatalf("expiry ttl = %s, ttl_set=%v, want 1m5s", fake.lastTTL, fake.ttlSet)
	}
}

func TestRedisStoreIncrementReturnsError(t *testing.T) {
	fake := &fakeRedisClient{incrErr: errors.New("boom")}
	store := NewRedisStore(fake)

	if _, err := store.Increment(context.Background(), 1, "GET:/api/admin/me", time.Unix(0, 0), time.Minute); err == nil {
		t.Fatal("expected error")
	}
}

func TestRedisStoreRetriesExpiryAfterPartialFailure(t *testing.T) {
	fake := &fakeRedisClient{expireErr: errors.New("expire unavailable")}
	store := NewRedisStore(fake)
	windowStart := time.Unix(120, 0)

	if _, err := store.Increment(context.Background(), 7, "GET:/api/admin/me", windowStart, time.Minute); err == nil {
		t.Fatal("expected the first expiry failure to be returned")
	}
	if fake.value != 1 || fake.ttlSet {
		t.Fatalf("first increment state: value=%d ttl_set=%v, want value=1 without TTL", fake.value, fake.ttlSet)
	}

	fake.expireErr = nil
	count, err := store.Increment(context.Background(), 7, "GET:/api/admin/me", windowStart, time.Minute)
	if err != nil {
		t.Fatalf("retry increment: %v", err)
	}
	if count != 2 {
		t.Fatalf("count = %d, want 2", count)
	}
	if !fake.ttlSet || fake.evalCalls != 2 {
		t.Fatalf("expiry recovery: ttl_set=%v eval_calls=%d, want TTL repaired on retry", fake.ttlSet, fake.evalCalls)
	}
}
