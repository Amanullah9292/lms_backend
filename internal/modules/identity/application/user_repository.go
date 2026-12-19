package application

import (
	"context"
	"time"

	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
)

type UserRepository interface {
	Create(ctx context.Context, user domain.User) error
	GetByEmail(ctx context.Context, email string) (domain.User, error)
	GetByID(ctx context.Context, id domain.UserID) (domain.User, error)
	UpdateProfile(ctx context.Context, id domain.UserID, patch domain.ProfileUpdate, at time.Time) (domain.User, error)
	DeleteUser(ctx context.Context, id domain.UserID) error
}
