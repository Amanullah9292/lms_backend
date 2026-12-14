// Package memory is an in-memory AssignmentStore for mocks and tests.
package memory

import (
	"context"
	"slices"
	"sync"

	"github.com/mac/fuuast_lms/internal/modules/access/application"
	"github.com/mac/fuuast_lms/internal/modules/access/domain"
)

// Store keeps assignments in insertion order. One mutex makes each Add
// and Remove atomic, like a DB transaction with unique indexes.
type Store struct {
	mu          sync.Mutex
	assignments []domain.RoleAssignment
	log         []domain.AssignmentLog
}

// NewStore returns an empty store.
func NewStore() *Store { return &Store{} }

var _ application.AssignmentStore = (*Store)(nil)

func (s *Store) ForUser(_ context.Context, userID string) ([]domain.RoleAssignment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := []domain.RoleAssignment{}
	for _, a := range s.assignments {
		if a.UserID == userID {
			out = append(out, a)
		}
	}

	return out, nil
}

func (s *Store) Get(_ context.Context, id string) (domain.RoleAssignment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	i := s.index(id)
	if i < 0 {
		return domain.RoleAssignment{}, domain.ErrAssignmentNotFound
	}

	return s.assignments[i], nil
}

func (s *Store) Add(_ context.Context, a domain.RoleAssignment, log domain.AssignmentLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, b := range s.assignments {
		if b.UserID == a.UserID && b.Role == a.Role && b.Scope == a.Scope {
			return domain.ErrAssignmentExists
		}

		if a.Role == domain.RoleCampusAdmin && b.Role == domain.RoleCampusAdmin && b.Scope == a.Scope {
			return domain.ErrCampusAdminExists
		}
	}

	s.assignments = append(s.assignments, a)
	s.log = append(s.log, log)

	return nil
}

func (s *Store) Remove(_ context.Context, id string, log domain.AssignmentLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	i := s.index(id)
	if i < 0 {
		return domain.ErrAssignmentNotFound
	}

	s.assignments = slices.Delete(s.assignments, i, i+1)
	s.log = append(s.log, log)

	return nil
}

// Log returns a copy of the audit log, oldest first.
func (s *Store) Log() []domain.AssignmentLog {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.log)
}

func (s *Store) index(id string) int {
	return slices.IndexFunc(s.assignments, func(a domain.RoleAssignment) bool { return a.ID == id })
}
