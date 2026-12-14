// Package token adapts the shared JWT service to identity's
// TokenIssuer and TokenVerifier ports.
package token

import (
	"context"

	"github.com/mac/fuuast_lms/internal/modules/identity/application"
	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
	"github.com/mac/fuuast_lms/internal/platform/security"
)

var (
	_ application.TokenIssuer   = (*JWT)(nil)
	_ application.TokenVerifier = (*JWT)(nil)
)

// JWT wraps security.JWTService. Errors pass through unchanged
// (security.ErrTokenExpired, security.ErrInvalidToken, ...).
type JWT struct {
	svc *security.JWTService
}

// NewJWT returns an adapter around svc.
func NewJWT(svc *security.JWTService) *JWT {
	return &JWT{svc: svc}
}

func (j *JWT) Issue(ctx context.Context, userID domain.UserID) (application.IssuedToken, error) {
	t, err := j.svc.Issue(ctx, string(userID))
	if err != nil {
		return application.IssuedToken{}, err
	}

	return application.IssuedToken{Value: t.Value, ID: t.ID, ExpiresAt: t.ExpiresAt}, nil
}

func (j *JWT) Verify(ctx context.Context, raw string) (application.TokenClaims, error) {
	c, err := j.svc.Verify(ctx, raw)
	if err != nil {
		return application.TokenClaims{}, err
	}

	return application.TokenClaims{
		UserID:    domain.UserID(c.Subject),
		TokenID:   c.ID,
		ExpiresAt: c.ExpiresAt,
	}, nil
}
