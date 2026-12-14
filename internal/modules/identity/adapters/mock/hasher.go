// Package mock holds identity adapters for local mock mode only
// (MOCK_AUTH=true). Nothing here is safe for production.
package mock

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"

	"github.com/mac/fuuast_lms/internal/modules/identity/application"
)

// hashPrefix marks mock hashes so they are never mistaken for real ones.
const hashPrefix = "mock-sha256$"

// PasswordHasher is a deliberately weak hasher for mock mode: unsalted,
// fast SHA-256. It keeps no plain text, but must be replaced by the
// bcrypt hasher (internal/platform/security) before real use.
type PasswordHasher struct{}

// NewPasswordHasher returns the mock hasher.
func NewPasswordHasher() PasswordHasher { return PasswordHasher{} }

var _ application.PasswordHasher = PasswordHasher{}

// Hash returns "mock-sha256$" + hex(sha256(password)).
func (PasswordHasher) Hash(ctx context.Context, password string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	return hashPrefix + digest(password), nil
}

// Verify reports whether password matches hash, comparing in constant time.
func (PasswordHasher) Verify(ctx context.Context, password, hash string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}

	want := hashPrefix + digest(password)

	return subtle.ConstantTimeCompare([]byte(want), []byte(hash)) == 1, nil
}

func digest(password string) string {
	sum := sha256.Sum256([]byte(password))
	return hex.EncodeToString(sum[:])
}
