package application

import (
	"context"
	"fmt"

	"github.com/mac/fuuast_lms/internal/modules/access/domain"
)

// Service implements AccessUseCases.
type Service struct {
	store    AssignmentStore
	users    UserDirectory
	campuses CampusDirectory
	now      Clock
	newID    IDGenerator
}

// NewService wires the access use cases to their ports.
func NewService(
	store AssignmentStore,
	users UserDirectory,
	campuses CampusDirectory,
	now Clock,
	newID IDGenerator,
) *Service {
	return &Service{store: store, users: users, campuses: campuses, now: now, newID: newID}
}

var _ AccessUseCases = (*Service)(nil)

// Assign checks the rules in this order: not self, actor may grant the
// role in the scope, user exists, campus exists. The store then enforces
// the duplicate and one-Campus-Admin rules atomically.
func (s *Service) Assign(ctx context.Context, actorID string, input AssignInput) (domain.RoleAssignment, error) {
	if input.UserID == "" {
		return domain.RoleAssignment{}, domain.ErrInvalidAssignee
	}

	if actorID == input.UserID {
		return domain.RoleAssignment{}, domain.ErrSelfAssign
	}

	if err := s.canGrant(ctx, actorID, input.Role, input.Scope); err != nil {
		return domain.RoleAssignment{}, err
	}

	if err := s.checkUser(ctx, input.UserID); err != nil {
		return domain.RoleAssignment{}, err
	}

	if err := s.checkCampus(ctx, input.Scope); err != nil {
		return domain.RoleAssignment{}, err
	}

	now := s.now()
	a := domain.RoleAssignment{
		ID:         s.newID(),
		UserID:     input.UserID,
		Role:       input.Role,
		Scope:      input.Scope,
		AssignedBy: actorID,
		AssignedAt: now,
	}

	if err := a.Validate(); err != nil {
		return domain.RoleAssignment{}, err
	}

	if err := s.store.Add(ctx, a, s.logEntry(domain.LogAssign, a, actorID)); err != nil {
		return domain.RoleAssignment{}, fmt.Errorf("add assignment: %w", err)
	}

	return a, nil
}

// Remove needs the same grant permission as assigning the role. Nobody
// removes their own assignment, and the Super Admin role is never
// grantable, so it can never be removed here.
func (s *Service) Remove(ctx context.Context, actorID string, assignmentID string) error {
	a, err := s.store.Get(ctx, assignmentID)
	if err != nil {
		return fmt.Errorf("get assignment: %w", err)
	}

	if a.UserID == actorID {
		return domain.ErrSelfAssign
	}

	if err := s.canGrant(ctx, actorID, a.Role, a.Scope); err != nil {
		return err
	}

	if err := s.store.Remove(ctx, a.ID, s.logEntry(domain.LogRemove, a, actorID)); err != nil {
		return fmt.Errorf("remove assignment: %w", err)
	}

	return nil
}

// AssignmentsOf returns the user's assignments.
func (s *Service) AssignmentsOf(ctx context.Context, userID string) ([]domain.RoleAssignment, error) {
	as, err := s.store.ForUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list assignments: %w", err)
	}

	return as, nil
}

func (s *Service) canGrant(ctx context.Context, actorID string, role domain.RoleID, scope domain.Scope) error {
	actor, err := s.store.ForUser(ctx, actorID)
	if err != nil {
		return fmt.Errorf("load actor assignments: %w", err)
	}

	return domain.CanGrant(actor, role, scope)
}

func (s *Service) checkUser(ctx context.Context, userID string) error {
	ok, err := s.users.UserExists(ctx, userID)
	if err != nil {
		return fmt.Errorf("check user: %w", err)
	}

	if !ok {
		return ErrUserNotFound
	}

	return nil
}

func (s *Service) checkCampus(ctx context.Context, scope domain.Scope) error {
	if scope.Kind != domain.ScopeCampus {
		return nil
	}

	ok, err := s.campuses.CampusExists(ctx, scope.CampusCode)
	if err != nil {
		return fmt.Errorf("check campus: %w", err)
	}

	if !ok {
		return ErrCampusNotFound
	}

	return nil
}

func (s *Service) logEntry(action domain.LogAction, a domain.RoleAssignment, actorID string) domain.AssignmentLog {
	return domain.AssignmentLog{
		ID:         s.newID(),
		Action:     action,
		Assignment: a,
		ActorID:    actorID,
		At:         s.now(),
	}
}
