package pcns

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStoreSeparatesSourceIPs(t *testing.T) {
	store := NewStore(time.Minute)
	store.PutPacket("192.0.2.10", Packet{Fields: map[string][]string{"4C": {"120.45"}}})
	store.PutPacket("192.0.2.11", Packet{Fields: map[string][]string{"4C": {"240.12"}}})

	gotA, ok := store.Get("192.0.2.10", "4C")
	require.True(t, ok, "missing field for first source")
	gotB, ok := store.Get("192.0.2.11", "4C")
	require.True(t, ok, "missing field for second source")

	assert.Equal(t, []string{"120.45"}, gotA)
	assert.Equal(t, []string{"240.12"}, gotB)
}

func TestStoreExpiresFields(t *testing.T) {
	now := time.Date(2026, 6, 20, 12, 0, 0, 0, time.UTC)
	store := NewStore(time.Minute)
	store.now = func() time.Time { return now }

	store.PutPacket("192.0.2.10", Packet{Fields: map[string][]string{"4C": {"120.45"}}})

	now = now.Add(time.Minute)
	_, ok := store.Get("192.0.2.10", "4C")
	assert.False(t, ok, "field should be expired at ttl boundary")

	assert.Equal(t, 1, store.Sweep())
	assert.Empty(t, store.Snapshot())
}

func TestRunSweeperStopsOnContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	store := NewStore(time.Minute)

	done := make(chan struct{})
	go func() {
		defer close(done)
		store.RunSweeper(ctx, time.Millisecond)
	}()

	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		require.Fail(t, "RunSweeper did not stop after context cancellation")
	}
}
