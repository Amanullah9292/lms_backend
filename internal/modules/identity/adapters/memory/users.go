// Package memory holds in-memory identity stores. They are safe for
// concurrent use and lose all data when the process stops.
package memory

import (
	"context"
	"sync"
	"time"

	"github.com/mac/fuuast_lms/internal/modules/identity/application"
	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
)

var _ application.UserRepository = (*UserRepository)(nil)

type userRecord struct {
	user    domain.User
	profile domain.Profile
}

// UserRepository is an in-memory application.UserRepository.
type UserRepository struct {
	mu      sync.RWMutex
	byID    map[domain.UserID]userRecord
	byEmail map[string]domain.UserID
}

// NewUserRepository returns an empty repository.
func NewUserRepository() *UserRepository {
	return &UserRepository{
		byID:    make(map[domain.UserID]userRecord),
		byEmail: make(map[string]domain.UserID),
	}
}

// Create stores user and profile. The email is expected to be
// normalized already; it is used as given.
func (r *UserRepository) Create(ctx context.Context, user domain.User, profile domain.Profile) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.byEmail[user.Email]; ok {
		return domain.ErrEmailTaken
	}

	r.byID[user.ID] = userRecord{user: user, profile: copyProfile(profile)}
	r.byEmail[user.Email] = user.ID

	return nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	if err := ctx.Err(); err != nil {
		return domain.User{}, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	id, ok := r.byEmail[email]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}

	return r.byID[id].user, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id domain.UserID) (domain.User, domain.Profile, error) {
	if err := ctx.Err(); err != nil {
		return domain.User{}, domain.Profile{}, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	rec, ok := r.byID[id]
	if !ok {
		return domain.User{}, domain.Profile{}, domain.ErrUserNotFound
	}

	return rec.user, copyProfile(rec.profile), nil
}

func (r *UserRepository) UpdateProfile(
	ctx context.Context,
	id domain.UserID,
	u domain.ProfileUpdate,
	at time.Time,
) (domain.Profile, error) {
	if err := ctx.Err(); err != nil {
		return domain.Profile{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	rec, ok := r.byID[id]
	if !ok {
		return domain.Profile{}, domain.ErrUserNotFound
	}

	rec.profile = rec.profile.Apply(u, at)
	r.byID[id] = rec

	return copyProfile(rec.profile), nil
}

// copyProfile returns p with its own DateOfBirth, so callers cannot
// change stored data through the pointer.
func copyProfile(p domain.Profile) domain.Profile {
	if p.DateOfBirth != nil {
		dob := *p.DateOfBirth
		p.DateOfBirth = &dob
	}

	return p
}
