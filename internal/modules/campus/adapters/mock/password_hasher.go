package mock

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/mac/fuuast_lms/internal/modules/campus/application"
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
		return "", fmt.Errorf("empty password")
	}

	// Deliberately not cryptographic.
	// This implementation is only for local mock development.
	return "mock-only-" + uuid.NewString(), nil
}

var _ application.PasswordHasher = (*PasswordHasher)(nil)
