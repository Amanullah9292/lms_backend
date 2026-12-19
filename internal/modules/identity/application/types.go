package application

import (
	"context"
	"errors"
	"time"

	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
)

var ErrUnauthenticated = errors.New("unauthenticated")

type SignUpInput struct {
	Email    string
	FullName string
	Password string
}

type Account struct {
	ID       domain.UserID
	Email    string
	FullName string
	Status   domain.UserStatus
}

type Session struct {
	Token     string
	ExpiresAt time.Time
	UserID    domain.UserID
}

type IssuedToken struct {
	Value     string
	ID        string
	ExpiresAt time.Time
}

type TokenClaims struct {
	UserID    domain.UserID
	TokenID   string
	ExpiresAt time.Time
}

type AuthUseCases interface {
	SignUp(ctx context.Context, in SignUpInput) (Account, error)
	Login(ctx context.Context, email, password string) (Session, error)
	Logout(ctx context.Context, rawToken string) error
	Authenticate(ctx context.Context, rawToken string) (domain.UserID, error)
}

type PasswordHasher interface {
	Hash(ctx context.Context, password string) (string, error)
	Verify(ctx context.Context, password, hash string) (bool, error)
}

type TokenIssuer interface {
	Issue(ctx context.Context, userID domain.UserID) (IssuedToken, error)
}

type TokenVerifier interface {
	Verify(ctx context.Context, raw string) (TokenClaims, error)
}

type TokenBlocklist interface {
	Block(ctx context.Context, tokenID string, until time.Time) error
	IsBlocked(ctx context.Context, tokenID string) (bool, error)
}

func toAccount(u domain.User) Account {
	return Account{
		ID:       u.ID,
		Email:    u.Email,
		FullName: u.FullName,
		Status:   u.Status,
	}
}
