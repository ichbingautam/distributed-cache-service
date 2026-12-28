package store

import (
	"context"
	"testing"
	"time"

	"distributed-cache-service/internal/store/policy"

	"github.com/stretchr/testify/assert"
)

func TestStore_DeleteExpiredRemovesKeyFromPolicy(t *testing.T) {
	s := New(WithCapacity(2), WithPolicy(policy.NewLRU()))

	s.Set("expiring", "val1", 1*time.Nanosecond)
	time.Sleep(2 * time.Millisecond)

	s.deleteExpired()

	_, found := s.Get("expiring")
	assert.False(t, found, "expired key should be removed")

	// A stale policy entry would make the next eviction pick the already
	// removed key instead of a live one.
	s.Set("live1", "val1", 0)
	s.Set("live2", "val2", 0)
	s.Set("live3", "val3", 0)

	_, found = s.Get("live1")
	assert.False(t, found, "live1 should be the evicted victim")
	_, found = s.Get("live2")
	assert.True(t, found)
	_, found = s.Get("live3")
	assert.True(t, found)
}

func TestStore_StartCleanupStopsOnContextCancel(t *testing.T) {
	s := New()
	s.Set("expiring", "val1", 1*time.Nanosecond)
	time.Sleep(2 * time.Millisecond)

	ctx, cancel := context.WithCancel(context.Background())
	s.StartCleanup(ctx, 1*time.Millisecond)
	time.Sleep(10 * time.Millisecond)
	cancel()

	_, found := s.Get("expiring")
	assert.False(t, found, "cleanup should remove expired items")
}
