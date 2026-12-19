package token

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/mac/fuuast_lms/internal/modules/identity/application"
	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
	"github.com/mac/fuuast_lms/internal/platform/security"
)

type JWT struct {
	svc *security.JWTService
}

func NewJWT(svc *security.JWTService) *JWT {
	return &JWT{svc: svc}
}

func (j *JWT) Issue(ctx context.Context, userID domain.UserID) (application.IssuedToken, error) {
	if err := ctx.Err(); err != nil {
		return application.IssuedToken{}, err
	}
	if j.svc == nil {
		return application.IssuedToken{}, fmt.Errorf("jwt service is nil")
	}

	tok, err := j.svc.Issue(ctx, string(userID))
	if err != nil {
		return application.IssuedToken{}, fmt.Errorf("issue token: %w", err)
	}

	return application.IssuedToken{
		Value:     tok.Value,
		ID:        tok.ID,
		ExpiresAt: tok.ExpiresAt.UTC(),
	}, nil
}

func (j *JWT) Verify(ctx context.Context, raw string) (application.TokenClaims, error) {
	if err := ctx.Err(); err != nil {
		return application.TokenClaims{}, err
	}
	if j.svc == nil {
		return application.TokenClaims{}, fmt.Errorf("jwt service is nil")
	}

	raw = strings.TrimSpace(raw)
	if raw == "" {
		return application.TokenClaims{}, application.ErrUnauthenticated
	}

	claims, err := j.svc.Verify(ctx, raw)
	if err != nil {
		return application.TokenClaims{}, application.ErrUnauthenticated
	}

	sub := strings.TrimSpace(claims.Subject)
	jti := strings.TrimSpace(claims.ID)
	if sub == "" || jti == "" {
		return application.TokenClaims{}, application.ErrUnauthenticated
	}

	var exp time.Time
	if !claims.ExpiresAt.IsZero() {
		exp = claims.ExpiresAt.UTC()
	}

	return application.TokenClaims{
		UserID:    domain.UserID(sub),
		TokenID:   jti,
		ExpiresAt: exp,
	}, nil
}
