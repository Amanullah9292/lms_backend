// Package security provides shared password hashing and token primitives.
//
// It deliberately uses plain strings instead of module domain types so
// that any module can adapt to it without platform depending on modules.
package security

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

const (
	// DefaultBcryptCost is the project-wide bcrypt work factor.
	DefaultBcryptCost = 12

	// MinPasswordBytes and MaxPasswordBytes bound accepted passwords.
	// bcrypt ignores input past 72 bytes, so longer passwords are
	// rejected instead of being silently truncated.
	MinPasswordBytes = 8
	MaxPasswordBytes = 72
)

var (
	// ErrPasswordLength is returned when a password is outside
	// MinPasswordBytes..MaxPasswordBytes.
	ErrPasswordLength = errors.New("password must be 8 to 72 bytes")

	// ErrInvalidCost is returned for a bcrypt cost outside the
	// range supported by the bcrypt package.
	ErrInvalidCost = errors.New("invalid bcrypt cost")
)

// BcryptHasher hashes and verifies passwords with bcrypt.
type BcryptHasher struct {
	cost int
}

// NewBcryptHasher returns a hasher using the given cost.
func NewBcryptHasher(cost int) (*BcryptHasher, error) {
	if cost < bcrypt.MinCost || cost > bcrypt.MaxCost {
		return nil, fmt.Errorf("%w: %d", ErrInvalidCost, cost)
	}

	return &BcryptHasher{cost: cost}, nil
}

// Hash returns the bcrypt hash of password.
func (h *BcryptHasher) Hash(
	ctx context.Context,
	password string,
) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	if !validPasswordLength(password) {
		return "", ErrPasswordLength
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), h.cost)
	if err != nil {
		return "", fmt.Errorf("bcrypt hash: %w", err)
	}

	return string(hash), nil
}

// Verify reports whether password matches hash.
//
// A mismatch, or a password outside the accepted length, returns
// (false, nil). An error is returned only for a malformed hash or a
// cancelled context.
func (h *BcryptHasher) Verify(
	ctx context.Context,
	password string,
	hash string,
) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}

	if !validPasswordLength(password) {
		return false, nil
	}

	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, bcrypt.ErrMismatchedHashAndPassword):
		return false, nil
	default:
		return false, fmt.Errorf("bcrypt verify: %w", err)
	}
}

func validPasswordLength(password string) bool {
	n := len(password) // bytes, not runes: bcrypt limit is in bytes
	return n >= MinPasswordBytes && n <= MaxPasswordBytes
}
