package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/mac/fuuast_lms/internal/modules/access/domain"
)

func campus(t *testing.T, code string) domain.Scope {
	t.Helper()
	s, err := domain.Campus(code)
	if err != nil {
		t.Fatalf("Campus(%q): %v", code, err)
	}
	return s
}

func assign(role domain.RoleID, scope domain.Scope) domain.RoleAssignment {
	return domain.RoleAssignment{ID: "a", UserID: "u", Role: role, Scope: scope, AssignedBy: "x", AssignedAt: time.Now()}
}

func TestHolds(t *testing.T) {
	pbk, isb := campus(t, "PBK001"), campus(t, "ISB001")
	uni := domain.University()

	super := []domain.RoleAssignment{assign(domain.RoleSuperAdmin, uni)}
	pbkAdmin := []domain.RoleAssignment{assign(domain.RoleCampusAdmin, pbk)}
	unknown := []domain.RoleAssignment{assign("dean", uni)}

	tests := []struct {
		name   string
		as     []domain.RoleAssignment
		perm   domain.Permission
		target domain.Scope
		want   bool
	}{
		{"super anywhere", super, domain.PermFinanceMarkPaid, isb, true},
		{"super university", super, domain.PermCampusCreate, uni, true},
		{"campus admin own campus", pbkAdmin, domain.PermCampusUpdate, pbk, true},
		{"campus admin other campus", pbkAdmin, domain.PermCampusUpdate, isb, false},
		{"campus admin lacks perm", pbkAdmin, domain.PermCampusCreate, pbk, false},
		{"campus admin not university", pbkAdmin, domain.PermCampusUpdate, uni, false},
		{"no assignments", nil, domain.PermCampusRead, pbk, false},
		{"unknown role gives nothing", unknown, domain.PermCampusRead, pbk, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := domain.Holds(tt.as, tt.perm, tt.target); got != tt.want {
				t.Fatalf("Holds = %v, want %v", got, tt.want)
			}
		})
	}

	if !domain.HoldsAnywhere(pbkAdmin, domain.PermCampusUpdate) ||
		domain.HoldsAnywhere(pbkAdmin, domain.PermCampusCreate) ||
		domain.HoldsAnywhere(unknown, domain.PermCampusRead) {
		t.Fatal("HoldsAnywhere wrong")
	}
}

func TestCanGrant(t *testing.T) {
	pbk, isb := campus(t, "PBK001"), campus(t, "ISB001")
	uni := domain.University()

	super := []domain.RoleAssignment{assign(domain.RoleSuperAdmin, uni)}
	manager := []domain.RoleAssignment{assign(domain.RoleCampusManager, uni)}
	pbkAdmin := []domain.RoleAssignment{assign(domain.RoleCampusAdmin, pbk)}
	finance := []domain.RoleAssignment{assign(domain.RoleFinanceAdmin, pbk)}

	tests := []struct {
		name  string
		actor []domain.RoleAssignment
		role  domain.RoleID
		scope domain.Scope
		want  error
	}{
		{"super grants campus manager", super, domain.RoleCampusManager, uni, nil},
		{"super grants campus admin", super, domain.RoleCampusAdmin, pbk, nil},
		{"super grants sub-admin", super, domain.RoleExamsAdmin, isb, nil},
		{"manager grants campus admin anywhere", manager, domain.RoleCampusAdmin, isb, nil},
		{"manager cannot grant sub-admin", manager, domain.RoleFinanceAdmin, pbk, domain.ErrCannotGrant},
		{"manager cannot grant university role", manager, domain.RoleCatalogManager, uni, domain.ErrCannotGrant},
		{"campus admin grants sub-admin own campus", pbkAdmin, domain.RoleAdmissionsAdmin, pbk, nil},
		{"campus admin not other campus", pbkAdmin, domain.RoleAdmissionsAdmin, isb, domain.ErrCannotGrant},
		{"campus admin cannot grant campus admin", pbkAdmin, domain.RoleCampusAdmin, pbk, domain.ErrCannotGrant},
		{"sub-admin cannot grant", finance, domain.RoleFinanceAdmin, pbk, domain.ErrCannotGrant},
		{"super admin never grantable", super, domain.RoleSuperAdmin, uni, domain.ErrNotGrantable},
		{"unknown role", super, "dean", uni, domain.ErrUnknownRole},
		{"campus role in university scope", super, domain.RoleCampusAdmin, uni, domain.ErrScopeMismatch},
		{"university role in campus scope", super, domain.RoleCatalogManager, pbk, domain.ErrScopeMismatch},
		{"bad scope", super, domain.RoleCampusAdmin, domain.Scope{Kind: domain.ScopeCampus, CampusCode: "bad"}, domain.ErrInvalidScope},
		{"no assignments", nil, domain.RoleExamsAdmin, pbk, domain.ErrCannotGrant},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := domain.CanGrant(tt.actor, tt.role, tt.scope)
			if !errors.Is(err, tt.want) || (tt.want == nil && err != nil) {
				t.Fatalf("CanGrant = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestAssignmentValidate(t *testing.T) {
	pbk := campus(t, "PBK001")

	tests := []struct {
		name string
		a    domain.RoleAssignment
		want error
	}{
		{"ok", assign(domain.RoleCampusAdmin, pbk), nil},
		{"super admin ok", assign(domain.RoleSuperAdmin, domain.University()), nil},
		{"no user", domain.RoleAssignment{Role: domain.RoleCampusAdmin, Scope: pbk}, domain.ErrInvalidAssignee},
		{"unknown role", assign("dean", pbk), domain.ErrUnknownRole},
		{"scope mismatch", assign(domain.RoleCampusAdmin, domain.University()), domain.ErrScopeMismatch},
		{"bad scope", assign(domain.RoleCampusAdmin, domain.Scope{Kind: domain.ScopeCampus}), domain.ErrInvalidScope},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.a.Validate()
			if !errors.Is(err, tt.want) || (tt.want == nil && err != nil) {
				t.Fatalf("Validate = %v, want %v", err, tt.want)
			}
		})
	}
}
