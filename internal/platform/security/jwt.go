package security

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// MinJWTSecretBytes is the minimum HS256 secret length.
const MinJWTSecretBytes = 32

var (
	// ErrSecretTooShort is returned when the signing secret is
	// shorter than MinJWTSecretBytes.
	ErrSecretTooShort = errors.New("jwt secret must be at least 32 bytes")

	// ErrInvalidTTL is returned when the token lifetime is not positive.
	ErrInvalidTTL = errors.New("jwt ttl must be positive")

	// ErrEmptySubject is returned when issuing a token without a subject.
	ErrEmptySubject = errors.New("jwt subject must not be empty")

	// ErrTokenExpired is returned when a token's exp is in the past.
	ErrTokenExpired = errors.New("token expired")

	// ErrInvalidToken is returned for any other verification failure:
	// bad signature, wrong algorithm, malformed token, missing claims.
	ErrInvalidToken = errors.New("invalid token")
)

// Token is a freshly issued signed token.
type Token struct {
	Value     string
	ID        string // jti
	ExpiresAt time.Time
}

// Claims are the verified claims of a token.
type Claims struct {
	Subject   string // sub
	ID        string // jti
	IssuedAt  time.Time
	ExpiresAt time.Time
}

// JWTService issues and verifies HS256-signed JWTs.
type JWTService struct {
	secret []byte
	ttl    time.Duration
	now    func() time.Time
	parser *jwt.Parser
}

// NewJWTService returns a service signing with secret.
//
// now may be nil, in which case time.Now is used.
func NewJWTService(
	secret []byte,
	ttl time.Duration,
	now func() time.Time,
) (*JWTService, error) {
	if len(secret) < MinJWTSecretBytes {
		return nil, ErrSecretTooShort
	}

	if ttl <= 0 {
		return nil, ErrInvalidTTL
	}

	if now == nil {
		now = time.Now
	}

	// Copy so later changes to the caller's slice cannot affect us.
	key := make([]byte, len(secret))
	copy(key, secret)

	s := &JWTService{
		secret: key,
		ttl:    ttl,
		now:    now,
	}

	s.parser = jwt.NewParser(
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithTimeFunc(func() time.Time { return s.now() }),
	)

	return s, nil
}

// Issue creates a signed token for subject with a new random jti.
func (s *JWTService) Issue(
	ctx context.Context,
	subject string,
) (Token, error) {
	if err := ctx.Err(); err != nil {
		return Token{}, err
	}

	if subject == "" {
		return Token{}, ErrEmptySubject
	}

	now := s.now()
	issuedAt := jwt.NewNumericDate(now)
	expiresAt := jwt.NewNumericDate(now.Add(s.ttl))
	id := uuid.NewString()

	claims := jwt.RegisteredClaims{
		Subject:   subject,
		ID:        id,
		IssuedAt:  issuedAt,
		ExpiresAt: expiresAt,
	}

	value, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).
		SignedString(s.secret)
	if err != nil {
		return Token{}, fmt.Errorf("sign jwt: %w", err)
	}

	return Token{
		Value:     value,
		ID:        id,
		ExpiresAt: expiresAt.Time,
	}, nil
}

// Verify checks signature, algorithm, exp, iat, and that sub and jti
// are present. Expired tokens return ErrTokenExpired; every other
// failure returns ErrInvalidToken.
func (s *JWTService) Verify(
	ctx context.Context,
	raw string,
) (Claims, error) {
	if err := ctx.Err(); err != nil {
		return Claims{}, err
	}

	var claims jwt.RegisteredClaims

	_, err := s.parser.ParseWithClaims(
		raw,
		&claims,
		func(*jwt.Token) (any, error) { return s.secret, nil },
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return Claims{}, ErrTokenExpired
		}

		return Claims{}, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}

	if claims.Subject == "" || claims.ID == "" || claims.IssuedAt == nil {
		return Claims{}, fmt.Errorf(
			"%w: missing sub, jti or iat",
			ErrInvalidToken,
		)
	}

	return Claims{
		Subject:   claims.Subject,
		ID:        claims.ID,
		IssuedAt:  claims.IssuedAt.Time,
		ExpiresAt: claims.ExpiresAt.Time,
	}, nil
}
