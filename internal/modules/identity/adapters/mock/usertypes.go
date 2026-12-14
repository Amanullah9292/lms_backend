package mock

import (
	"context"
	"sync"

	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
	"github.com/mac/fuuast_lms/internal/platform/authctx"
)

// UserTypes maps users to a temporary type label (super_admin,
// campus_admin, user, student) and, for campus admins, the campus they
// manage. M2 replaces it with real roles. It is safe for concurrent use.
type UserTypes struct {
	mu       sync.RWMutex
	byID     map[domain.UserID]authctx.UserType
	campusOf map[domain.UserID]string
}

// NewUserTypes returns an empty store.
func NewUserTypes() *UserTypes {
	return &UserTypes{
		byID:     make(map[domain.UserID]authctx.UserType),
		campusOf: make(map[domain.UserID]string),
	}
}

// SetCampus records the campus code a campus admin manages.
func (t *UserTypes) SetCampus(id domain.UserID, campusCode string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.campusOf[id] = campusCode
}

// CampusOf returns the campus code recorded for the user, or "".
func (t *UserTypes) CampusOf(_ context.Context, id domain.UserID) string {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return t.campusOf[id]
}

// Set records the type of a user, replacing any earlier value.
func (t *UserTypes) Set(id domain.UserID, typ authctx.UserType) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.byID[id] = typ
}

// TypeOf returns the user's type. Users without one (for example those
// who signed up) are TypeUser.
func (t *UserTypes) TypeOf(_ context.Context, id domain.UserID) authctx.UserType {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if typ, ok := t.byID[id]; ok {
		return typ
	}

	return authctx.TypeUser
}
