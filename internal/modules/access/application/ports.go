// Package application holds the access use cases and the ports they
// depend on. Adapters implement the ports.
package application

import (
	"context"
	"time"

	"github.com/mac/fuuast_lms/internal/modules/access/domain"
)

// AssignmentStore keeps role assignments and their audit log.
type AssignmentStore interface {
	// ForUser returns the user's assignments, oldest first. A user with
	// none gets an empty slice.
	ForUser(ctx context.Context, userID string) ([]domain.RoleAssignment, error)

	// Get returns domain.ErrAssignmentNotFound if id is unknown.
	Get(ctx context.Context, id string) (domain.RoleAssignment, error)

	// Add stores a and its log entry in one atomic step. It returns
	// domain.ErrAssignmentExists when the user already holds the role in
	// the scope, and domain.ErrCampusAdminExists when the campus already
	// has a Campus Admin. Both checks are part of the same atomic step.
	Add(ctx context.Context, a domain.RoleAssignment, log domain.AssignmentLog) error

	// Remove deletes the assignment and stores the log entry in one
	// atomic step. Returns domain.ErrAssignmentNotFound if id is unknown.
	Remove(ctx context.Context, id string, log domain.AssignmentLog) error
}

// UserDirectory tells access whether an identity user exists, so access
// does not import the identity module.
type UserDirectory interface {
	UserExists(ctx context.Context, userID string) (bool, error)
}

// CampusDirectory tells access whether a campus exists, so access does
// not import the campus module.
type CampusDirectory interface {
	CampusExists(ctx context.Context, code string) (bool, error)
}

// Clock returns the current time.
type Clock func() time.Time

// IDGenerator returns a new unique ID.
type IDGenerator func() string

// AssignInput is one request to give a user a role in a scope.
type AssignInput struct {
	UserID string
	Role   domain.RoleID
	Scope  domain.Scope
}

// AccessUseCases is the inbound port for HTTP and the route guard.
type AccessUseCases interface {
	// Assign gives input.UserID the role in the scope on behalf of actorID.
	Assign(ctx context.Context, actorID string, input AssignInput) (domain.RoleAssignment, error)

	// Remove deletes an assignment on behalf of actorID.
	Remove(ctx context.Context, actorID string, assignmentID string) error

	// AssignmentsOf returns the user's assignments.
	AssignmentsOf(ctx context.Context, userID string) ([]domain.RoleAssignment, error)
}
