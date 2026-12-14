package memory

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fakeClock is a settable clock safe for concurrent reads.
type fakeClock struct {
	nanos atomic.Int64
}

func newFakeClock(t time.Time) *fakeClock {
	c := &fakeClock{}
	c.Set(t)

	return c
}

func (c *fakeClock) Now() time.Time      { return time.Unix(0, c.nanos.Load()).UTC() }
func (c *fakeClock) Set(t time.Time)     { c.nanos.Store(t.UnixNano()) }
func (c *fakeClock) Add(d time.Duration) { c.nanos.Add(int64(d)) }

func mustBlocked(t *testing.T, b *TokenBlocklist, id string, want bool) {
	t.Helper()

	got, err := b.IsBlocked(context.Background(), id)
	if err != nil {
		t.Fatalf("IsBlocked(%s): %v", id, err)
	}
	if got != want {
		t.Errorf("IsBlocked(%s) = %v, want %v", id, got, want)
	}
}

func TestTokenBlocklistBlockAndExpire(t *testing.T) {
	ctx := context.Background()
	clock := newFakeClock(testTime)
	b := NewTokenBlocklist(clock.Now)

	mustBlocked(t, b, "t1", false)

	if err := b.Block(ctx, "t1", testTime.Add(time.Hour)); err != nil {
		t.Fatalf("Block: %v", err)
	}
	mustBlocked(t, b, "t1", true)
	mustBlocked(t, b, "t2", false)

	clock.Add(time.Hour - time.Nanosecond)
	mustBlocked(t, b, "t1", true)

	clock.Add(time.Nanosecond) // exactly at expiry
	mustBlocked(t, b, "t1", false)
}

func TestTokenBlocklistAlreadyExpired(t *testing.T) {
	clock := newFakeClock(testTime)
	b := NewTokenBlocklist(clock.Now)

	if err := b.Block(context.Background(), "t1", testTime.Add(-time.Minute)); err != nil {
		t.Fatalf("Block: %v", err)
	}
	mustBlocked(t, b, "t1", false)

	if len(b.until) != 0 {
		t.Errorf("expired token stored: %v", b.until)
	}
}

func TestTokenBlocklistKeepsLaterExpiry(t *testing.T) {
	ctx := context.Background()
	clock := newFakeClock(testTime)
	b := NewTokenBlocklist(clock.Now)

	if err := b.Block(ctx, "t1", testTime.Add(2*time.Hour)); err != nil {
		t.Fatalf("Block: %v", err)
	}
	if err := b.Block(ctx, "t1", testTime.Add(time.Hour)); err != nil {
		t.Fatalf("Block: %v", err)
	}

	clock.Add(90 * time.Minute)
	mustBlocked(t, b, "t1", true)
}

func TestTokenBlocklistPrunesOnBlock(t *testing.T) {
	ctx := context.Background()
	clock := newFakeClock(testTime)
	b := NewTokenBlocklist(clock.Now)

	if err := b.Block(ctx, "old", testTime.Add(time.Minute)); err != nil {
		t.Fatalf("Block: %v", err)
	}

	clock.Add(time.Hour)
	if err := b.Block(ctx, "new", testTime.Add(2*time.Hour)); err != nil {
		t.Fatalf("Block: %v", err)
	}

	if _, ok := b.until["old"]; ok {
		t.Error("expired entry not pruned")
	}
	if _, ok := b.until["new"]; !ok {
		t.Error("new entry missing")
	}
}

func TestTokenBlocklistNilClockUsesTimeNow(t *testing.T) {
	b := NewTokenBlocklist(nil)

	if err := b.Block(context.Background(), "t1", time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("Block: %v", err)
	}
	mustBlocked(t, b, "t1", true)
}

func TestTokenBlocklistCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	b := NewTokenBlocklist(nil)

	if err := b.Block(ctx, "t1", time.Now().Add(time.Hour)); !errors.Is(err, context.Canceled) {
		t.Errorf("Block = %v, want context.Canceled", err)
	}
	if _, err := b.IsBlocked(ctx, "t1"); !errors.Is(err, context.Canceled) {
		t.Errorf("IsBlocked = %v, want context.Canceled", err)
	}
}

func TestTokenBlocklistConcurrent(t *testing.T) {
	ctx := context.Background()
	clock := newFakeClock(testTime)
	b := NewTokenBlocklist(clock.Now)

	const n = 50
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id := fmt.Sprintf("t%d", i)
			if err := b.Block(ctx, id, testTime.Add(time.Hour)); err != nil {
				t.Errorf("Block: %v", err)
			}
			if _, err := b.IsBlocked(ctx, id); err != nil {
				t.Errorf("IsBlocked: %v", err)
			}
		}()
	}
	wg.Wait()

	for i := range n {
		mustBlocked(t, b, fmt.Sprintf("t%d", i), true)
	}
}
