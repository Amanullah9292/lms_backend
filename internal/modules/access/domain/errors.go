// Package domain holds the access model: fixed permissions, fixed roles
// (bundles of permissions), scopes and role assignments. Code checks
// permissions, never role names.
package domain

import "errors"

var (
	ErrUnknownRole     = errors.New("unknown role")
	ErrInvalidScope    = errors.New("invalid scope")
	ErrScopeMismatch   = errors.New("role cannot be assigned in this scope")
	ErrNotGrantable    = errors.New("role cannot be granted")
	ErrCannotGrant     = errors.New("not allowed to grant this role")
	ErrInvalidAssignee = errors.New("invalid assignee")

	// ErrSelfAssign: nobody assigns or removes their own roles.
	ErrSelfAssign = errors.New("cannot change own role assignments")

	// ErrAssignmentExists: the user already holds this role in this scope.
	ErrAssignmentExists = errors.New("role assignment already exists")

	ErrAssignmentNotFound = errors.New("role assignment not found")

	// ErrCampusAdminExists: a campus has at most one Campus Admin. The
	// check needs stored data, so the service returns it.
	ErrCampusAdminExists = errors.New("campus already has a campus admin")
)
