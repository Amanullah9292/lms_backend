package security

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const MinJWTSecretBytes = 32

type Token struct {
	Value     string
	ID        string
	ExpiresAt time.Time
}

type Claims struct {
	Subject   string
	ID        string
	ExpiresAt time.Time
}

type JWTService struct {
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

func NewJWTService(secret []byte, ttl time.Duration, now func() time.Time) (*JWTService, error) {
	if len(secret) < MinJWTSecretBytes {
		return nil, fmt.Errorf("jwt secret must be at least %d bytes", MinJWTSecretBytes)
	}
	if ttl <= 0 {
		ttl = time.Hour
	}
	if now == nil {
		now = time.Now
	}
	key := make([]byte, len(secret))
	copy(key, secret)

	return &JWTService{
		secret: key,
		ttl:    ttl,
		now:    now,
	}, nil
}
func (s *JWTService) Issue(ctx context.Context, subject string) (Token, error) {
	if err := ctx.Err(); err != nil {
		return Token{}, err
	}
	sub := strings.TrimSpace(subject)
	if sub == "" {
		return Token{}, fmt.Errorf("subject is required")
	}

	issuedAt := s.now().UTC()
	expiresAt := issuedAt.Add(s.ttl)
	jti := uuid.NewString()

	reg := jwt.RegisteredClaims{
		Subject:   sub,
		ID:        jti,
		IssuedAt:  jwt.NewNumericDate(issuedAt),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, reg).SignedString(s.secret)
	if err != nil {
		return Token{}, fmt.Errorf("sign jwt: %w", err)
	}

	return Token{
		Value:     signed,
		ID:        jti,
		ExpiresAt: expiresAt,
	}, nil
}

func (s *JWTService) Verify(ctx context.Context, raw string) (Claims, error) {
	if err := ctx.Err(); err != nil {
		return Claims{}, err
	}

	var reg jwt.RegisteredClaims
	parsed, err := jwt.ParseWithClaims(raw, &reg, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return s.secret, nil
	})
	if err != nil || !parsed.Valid {
		return Claims{}, fmt.Errorf("invalid token")
	}

	var exp time.Time
	if reg.ExpiresAt != nil {
		exp = reg.ExpiresAt.Time.UTC()
	}

	return Claims{
		Subject:   reg.Subject,
		ID:        reg.ID,
		ExpiresAt: exp,
	}, nil
}
