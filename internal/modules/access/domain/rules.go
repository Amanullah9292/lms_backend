package domain

// Holds reports whether any of assignments gives perm in target. A
// university assignment covers every campus. Assignments with an unknown
// role give nothing.
func Holds(assignments []RoleAssignment, perm Permission, target Scope) bool {
	for _, a := range assignments {
		role, err := RoleByID(a.Role)
		if err != nil {
			continue
		}

		if role.Has(perm) && a.Scope.Covers(target) {
			return true
		}
	}

	return false
}

// HoldsAnywhere reports whether any assignment gives perm in some scope.
// The route guard uses it; the service then checks the exact scope.
func HoldsAnywhere(assignments []RoleAssignment, perm Permission) bool {
	for _, a := range assignments {
		if role, err := RoleByID(a.Role); err == nil && role.Has(perm) {
			return true
		}
	}

	return false
}

// CanGrant reports whether an actor holding actorAssignments may assign
// roleID in scope. The actor needs the role's grant permission in that
// scope; it does not need the role's other permissions.
//
// The one-Campus-Admin-per-campus rule needs stored data and is checked
// by the service (ErrCampusAdminExists).
func CanGrant(actorAssignments []RoleAssignment, roleID RoleID, scope Scope) error {
	role, err := RoleByID(roleID)
	if err != nil {
		return err
	}

	if !role.Grantable() {
		return ErrNotGrantable
	}

	if err := checkScope(role, scope); err != nil {
		return err
	}

	if !Holds(actorAssignments, role.GrantedWith, scope) {
		return ErrCannotGrant
	}

	return nil
}
