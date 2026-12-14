package application

import (
	"context"
	"time"

	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
)

// AuthUseCases are the sign-up, login and token operations.
type AuthUseCases interface {
	SignUp(ctx context.Context, in SignUpInput) (Account, error)
	Login(ctx context.Context, email, password string) (Session, error)
	Logout(ctx context.Context, rawToken string) error
	// Authenticate is used by HTTP middleware on every protected request.
	Authenticate(ctx context.Context, rawToken string) (domain.UserID, error)
}

// ProfileUseCases manage the current user's own data.
type ProfileUseCases interface {
	GetMe(ctx context.Context, id domain.UserID) (Me, error)
	UpdateProfile(ctx context.Context, id domain.UserID, u domain.ProfileUpdate) (domain.Profile, error)
	ListQualifications(ctx context.Context, id domain.UserID) ([]domain.Qualification, error)
	AddQualification(ctx context.Context, id domain.UserID, in QualificationInput) (domain.Qualification, error)
	// UpdateQualification replaces every input field (full replace).
	UpdateQualification(ctx context.Context, id domain.UserID, qid string, in QualificationInput) (domain.Qualification, error)
	DeleteQualification(ctx context.Context, id domain.UserID, qid string) error
}

// SignUpInput is the raw sign-up request.
type SignUpInput struct {
	Email    string
	Password string
	FullName string
}

// Account is a user as shown outside the application layer.
// It never carries the password hash.
type Account struct {
	ID        domain.UserID
	Email     string
	Status    domain.UserStatus
	CreatedAt time.Time
}

// Session is the result of a successful login.
type Session struct {
	Token     string
	ExpiresAt time.Time
	UserID    domain.UserID
}

// Me is everything the current user sees about themselves.
type Me struct {
	Account         Account
	Profile         domain.Profile
	Qualifications  []domain.Qualification
	ProfileComplete bool // ready to apply for admission
}

// QualificationInput is the raw add / replace request.
type QualificationInput struct {
	Type          string
	Board         string
	PassingYear   int
	ObtainedMarks int
	TotalMarks    int
}

func toAccount(u domain.User) Account {
	return Account{ID: u.ID, Email: u.Email, Status: u.Status, CreatedAt: u.CreatedAt}
}
