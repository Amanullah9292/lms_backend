// Package application holds identity use cases and the ports
// (interfaces) they depend on. Adapters implement the ports.
package application

import (
	"context"
	"time"

	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
)

// UserRepository stores users together with their profiles.
type UserRepository interface {
	// Create stores a new user and profile.
	// Returns domain.ErrEmailTaken if the email is already used.
	Create(ctx context.Context, user domain.User, profile domain.Profile) error

	// GetByEmail returns domain.ErrUserNotFound if no user has email.
	// email must already be normalized.
	GetByEmail(ctx context.Context, email string) (domain.User, error)

	// GetByID returns domain.ErrUserNotFound if id is unknown.
	GetByID(ctx context.Context, id domain.UserID) (domain.User, domain.Profile, error)

	// UpdateProfile applies an already validated update and returns the
	// new profile. Returns domain.ErrUserNotFound if id is unknown.
	UpdateProfile(ctx context.Context, id domain.UserID, u domain.ProfileUpdate, at time.Time) (domain.Profile, error)
}

// QualificationRepository stores each user's qualifications.
type QualificationRepository interface {
	// List returns the user's qualifications in the order they were added.
	List(ctx context.Context, userID domain.UserID) ([]domain.Qualification, error)

	// Add stores q. q.ID and q.UserID must be set.
	Add(ctx context.Context, q domain.Qualification) error

	// Update replaces the stored qualification with q.ID.
	// Returns domain.ErrQualificationNotFound if it does not exist or
	// does not belong to q.UserID.
	Update(ctx context.Context, q domain.Qualification) error

	// Delete removes the qualification.
	// Returns domain.ErrQualificationNotFound if it does not exist or
	// does not belong to userID.
	Delete(ctx context.Context, userID domain.UserID, id string) error
}

// PasswordHasher hashes and checks passwords.
type PasswordHasher interface {
	Hash(ctx context.Context, password string) (string, error)
	// Verify returns (false, nil) when the password does not match.
	Verify(ctx context.Context, password, hash string) (bool, error)
}

// IssuedToken is a freshly issued access token.
type IssuedToken struct {
	Value     string
	ID        string // unique token id (jti)
	ExpiresAt time.Time
}

// TokenClaims are the verified contents of an access token.
type TokenClaims struct {
	UserID    domain.UserID
	TokenID   string
	ExpiresAt time.Time
}

// TokenIssuer creates signed access tokens.
type TokenIssuer interface {
	Issue(ctx context.Context, userID domain.UserID) (IssuedToken, error)
}

// TokenVerifier checks a raw token's signature, algorithm and expiry.
type TokenVerifier interface {
	Verify(ctx context.Context, raw string) (TokenClaims, error)
}

// TokenBlocklist remembers logged-out tokens until they expire.
type TokenBlocklist interface {
	Block(ctx context.Context, tokenID string, until time.Time) error
	IsBlocked(ctx context.Context, tokenID string) (bool, error)
}
