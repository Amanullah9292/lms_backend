package domain_test

import (
	"errors"
	"testing"

	"github.com/mac/fuuast_lms/internal/modules/access/domain"
)

func TestRoleCatalogue(t *testing.T) {
	seen := map[domain.RoleID]bool{}

	for _, r := range domain.Roles() {
		if seen[r.ID] {
			t.Fatalf("duplicate role %q", r.ID)
		}
		seen[r.ID] = true

		if r.Name == "" || len(r.Permissions) == 0 {
			t.Fatalf("role %q has no name or permissions", r.ID)
		}
		if r.ScopeKind != domain.ScopeUniversity && r.ScopeKind != domain.ScopeCampus {
			t.Fatalf("role %q scope kind %q", r.ID, r.ScopeKind)
		}
		for _, p := range r.Permissions {
			if !p.Known() {
				t.Fatalf("role %q has unknown permission %q", r.ID, p)
			}
		}
		if r.Grantable() && !r.GrantedWith.Known() {
			t.Fatalf("role %q granted with unknown permission %q", r.ID, r.GrantedWith)
		}
	}

	if len(seen) != 11 {
		t.Fatalf("roles = %d, want 11", len(seen))
	}

	// Only the Super Admin is not grantable, and it holds everything.
	super, err := domain.RoleByID(domain.RoleSuperAdmin)
	if err != nil || super.Grantable() || super.ScopeKind != domain.ScopeUniversity {
		t.Fatalf("super admin = %+v, %v", super, err)
	}
	for _, p := range domain.AllPermissions() {
		if !super.Has(p) {
			t.Fatalf("super admin lacks %q", p)
		}
	}
	for _, r := range domain.Roles() {
		if r.ID != domain.RoleSuperAdmin && !r.Grantable() {
			t.Fatalf("role %q not grantable", r.ID)
		}
	}
}

func TestRolesReturnsCopies(t *testing.T) {
	r := domain.Roles()
	r[0].Permissions[0] = "hacked"
	r[0].ID = "hacked"

	again, err := domain.RoleByID(domain.RoleSuperAdmin)
	if err != nil || again.Permissions[0] == "hacked" {
		t.Fatalf("catalogue changed through returned slice")
	}
}

func TestRoleByIDUnknown(t *testing.T) {
	if _, err := domain.RoleByID("dean"); !errors.Is(err, domain.ErrUnknownRole) {
		t.Fatalf("err = %v, want ErrUnknownRole", err)
	}
	if domain.Permission("x.y").Known() {
		t.Fatal("unknown permission reported known")
	}
}
