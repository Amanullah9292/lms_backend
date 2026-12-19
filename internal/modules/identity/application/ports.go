// Package application holds identity use cases and the ports
// (interfaces) they depend on. Adapters implement the ports.
package application

import (
	"context"

	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
)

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
