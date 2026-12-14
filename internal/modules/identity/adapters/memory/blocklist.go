package memory

import (
	"context"
	"sync"
	"time"

	"github.com/mac/fuuast_lms/internal/modules/identity/application"
)

var _ application.TokenBlocklist = (*TokenBlocklist)(nil)

// TokenBlocklist is an in-memory application.TokenBlocklist.
// Expired entries are removed whenever Block runs.
type TokenBlocklist struct {
	mu    sync.RWMutex
	until map[string]time.Time
	now   func() time.Time
}

// NewTokenBlocklist returns an empty blocklist. now may be nil, in
// which case time.Now is used.
func NewTokenBlocklist(now func() time.Time) *TokenBlocklist {
	if now == nil {
		now = time.Now
	}

	return &TokenBlocklist{until: make(map[string]time.Time), now: now}
}

// Block marks tokenID as blocked until the given time. Blocking the
// same id again keeps the later time.
func (b *TokenBlocklist) Block(ctx context.Context, tokenID string, until time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	now := b.now()

	b.mu.Lock()
	defer b.mu.Unlock()

	for id, t := range b.until {
		if !now.Before(t) {
			delete(b.until, id)
		}
	}

	if until.After(now) && until.After(b.until[tokenID]) {
		b.until[tokenID] = until
	}

	return nil
}

// IsBlocked reports whether tokenID is blocked and not yet expired.
func (b *TokenBlocklist) IsBlocked(ctx context.Context, tokenID string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}

	b.mu.RLock()
	t, ok := b.until[tokenID]
	b.mu.RUnlock()

	return ok && b.now().Before(t), nil
}
