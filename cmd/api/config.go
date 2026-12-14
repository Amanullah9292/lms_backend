package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/mac/fuuast_lms/internal/platform/security"
)

// tokenTTL is the access token lifetime (decided: 1h, no refresh).
const tokenTTL = time.Hour

// config is read from the environment once at startup.
type config struct {
	// MockAuth is true only when MOCK_AUTH is exactly "true". It turns on
	// the seeded mock logins, the PBK001 campus and the [MOCK] login log.
	MockAuth bool

	// JWTSecret signs access tokens. Never log it.
	JWTSecret []byte
}

var errNoJWTSecret = errors.New("JWT_SECRET is required")

// loadConfig reads the settings with getenv (os.Getenv in main).
func loadConfig(getenv func(string) string) (config, error) {
	secret := getenv("JWT_SECRET")
	if secret == "" {
		return config{}, errNoJWTSecret
	}

	if len(secret) < security.MinJWTSecretBytes {
		return config{}, fmt.Errorf("JWT_SECRET must be at least %d bytes", security.MinJWTSecretBytes)
	}

	return config{
		MockAuth:  getenv("MOCK_AUTH") == "true",
		JWTSecret: []byte(secret),
	}, nil
}
