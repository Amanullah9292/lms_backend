package mock

import (
	"context"
	"errors"
	"log"
)

type PasswordHasher struct{}

func NewPasswordHasher() *PasswordHasher {
	return &PasswordHasher{}
}

func (h *PasswordHasher) HashPassword(
	ctx context.Context,
	password string,
) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	if password == "" {
		return "", errors.New("password cannot be empty")
	}

	// This is deliberately NOT a real password hash.
	// It exists only to exercise the bootstrap flow.
	log.Println("[MOCK] Password would be securely hashed")

	return "mock-password-hash-not-for-production", nil
}
