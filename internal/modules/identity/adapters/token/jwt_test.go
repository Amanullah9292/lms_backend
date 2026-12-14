package token

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/mac/fuuast_lms/internal/platform/security"
)

func newAdapter(t *testing.T, now func() time.Time) *JWT {
	t.Helper()

	svc, err := security.NewJWTService([]byte(strings.Repeat("k", 32)), time.Hour, now)
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}

	return NewJWT(svc)
}

func TestJWTIssueVerify(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	j := newAdapter(t, func() time.Time { return start })

	tok, err := j.Issue(ctx, "user-1")
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if tok.Value == "" || tok.ID == "" || !tok.ExpiresAt.Equal(start.Add(time.Hour)) {
		t.Errorf("token = %+v", tok)
	}

	c, err := j.Verify(ctx, tok.Value)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if c.UserID != "user-1" || c.TokenID != tok.ID || !c.ExpiresAt.Equal(tok.ExpiresAt) {
		t.Errorf("claims = %+v, token = %+v", c, tok)
	}
}

func TestJWTErrorsPassThrough(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	j := newAdapter(t, func() time.Time { return now })

	if _, err := j.Issue(ctx, ""); !errors.Is(err, security.ErrEmptySubject) {
		t.Errorf("Issue empty = %v, want ErrEmptySubject", err)
	}
	if _, err := j.Verify(ctx, "garbage"); !errors.Is(err, security.ErrInvalidToken) {
		t.Errorf("Verify garbage = %v, want ErrInvalidToken", err)
	}

	tok, err := j.Issue(ctx, "user-1")
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	later := newAdapter(t, func() time.Time { return now.Add(2 * time.Hour) })
	if _, err := later.Verify(ctx, tok.Value); !errors.Is(err, security.ErrTokenExpired) {
		t.Errorf("Verify expired = %v, want ErrTokenExpired", err)
	}
}
