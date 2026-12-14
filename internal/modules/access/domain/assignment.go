package domain

import "time"

// RoleAssignment gives one user one role in one scope. UserID and
// AssignedBy are identity user IDs as plain strings, so access does not
// import identity. AssignedBy is "bootstrap" for the Super Admin.
type RoleAssignment struct {
	ID         string
	UserID     string
	Role       RoleID
	Scope      Scope
	AssignedBy string
	AssignedAt time.Time
}

// Validate checks the assignment's own fields: a user, a known role and
// a valid scope of the role's kind. Who may grant it is CanGrant's job.
func (a RoleAssignment) Validate() error {
	if a.UserID == "" {
		return ErrInvalidAssignee
	}

	role, err := RoleByID(a.Role)
	if err != nil {
		return err
	}

	return checkScope(role, a.Scope)
}

func checkScope(role Role, scope Scope) error {
	if err := scope.Validate(); err != nil {
		return err
	}

	if scope.Kind != role.ScopeKind {
		return ErrScopeMismatch
	}

	return nil
}
