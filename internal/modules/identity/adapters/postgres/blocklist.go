package postgres

import (
	"context"
	"time"

	"github.com/mac/fuuast_lms/internal/modules/identity/application"
)

var _ application.TokenBlocklist = (*Store)(nil)

// Block records a token's JTI in token_blocklist until its expiration timestamp.
func (s *Store) Block(ctx context.Context, tokenID string, until time.Time) error {
	if tokenID == "" {
		return nil
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO token_blocklist (token_id, blocked_until)
		VALUES ($1, $2)
		ON CONFLICT (token_id) DO UPDATE
		SET blocked_until = GREATEST(token_blocklist.blocked_until, EXCLUDED.blocked_until)
	`, tokenID, until.UTC())
	return err
}

// IsBlocked reports whether tokenID has an unexpired entry in token_blocklist.
func (s *Store) IsBlocked(ctx context.Context, tokenID string) (bool, error) {
	if tokenID == "" {
		return false, nil
	}
	var blocked bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM token_blocklist
			WHERE token_id = $1 AND blocked_until > now()
		)
	`, tokenID).Scan(&blocked)
	return blocked, err
}
