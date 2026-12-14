package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/mac/fuuast_lms/internal/modules/access/adapters/memory"
	"github.com/mac/fuuast_lms/internal/modules/access/application"
	"github.com/mac/fuuast_lms/internal/modules/access/domain"
)

var (
	uni = domain.University()
	pbk = domain.Scope{Kind: domain.ScopeCampus, CampusCode: "PBK001"}
	isb = domain.Scope{Kind: domain.ScopeCampus, CampusCode: "ISB001"}
)

// Users in every test:
//
//	root      super admin (bootstrap)
//	manager   campus manager
//	pbkadmin  campus admin of PBK001
//	alice, bob plain users
type fixture struct {
	svc   *application.Service
	store *memory.Store
}

func newFixture(t *testing.T, users fakeUsers, campuses fakeCampuses) fixture {
	t.Helper()
	store := memory.NewStore()
	ctx := context.Background()

	seed := []domain.RoleAssignment{
		{ID: "s-root", UserID: "root", Role: domain.RoleSuperAdmin, Scope: uni, AssignedBy: "bootstrap", AssignedAt: fixedNow},
		{ID: "s-manager", UserID: "manager", Role: domain.RoleCampusManager, Scope: uni, AssignedBy: "root", AssignedAt: fixedNow},
		{ID: "s-pbkadmin", UserID: "pbkadmin", Role: domain.RoleCampusAdmin, Scope: pbk, AssignedBy: "manager", AssignedAt: fixedNow},
	}
	for _, a := range seed {
		if err := store.Add(ctx, a, domain.AssignmentLog{ID: "l-" + a.ID, Action: domain.LogAssign, Assignment: a}); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}

	if users.ids == nil {
		users.ids = map[string]bool{"root": true, "manager": true, "pbkadmin": true, "alice": true, "bob": true}
	}
	if campuses.codes == nil {
		campuses.codes = map[string]bool{"PBK001": true, "ISB001": true}
	}

	return fixture{
		svc:   application.NewService(store, users, campuses, clock, sequentialIDs()),
		store: store,
	}
}

func TestAssign(t *testing.T) {
	tests := []struct {
		name     string
		users    fakeUsers
		campuses fakeCampuses
		actor    string
		in       application.AssignInput
		want     error
	}{
		{"super assigns campus manager", fakeUsers{}, fakeCampuses{}, "root", application.AssignInput{UserID: "alice", Role: domain.RoleCampusManager, Scope: uni}, nil},
		{"manager assigns campus admin", fakeUsers{}, fakeCampuses{}, "manager", application.AssignInput{UserID: "alice", Role: domain.RoleCampusAdmin, Scope: isb}, nil},
		{"campus admin assigns sub-admin", fakeUsers{}, fakeCampuses{}, "pbkadmin", application.AssignInput{UserID: "alice", Role: domain.RoleFinanceAdmin, Scope: pbk}, nil},

		{"empty user", fakeUsers{}, fakeCampuses{}, "root", application.AssignInput{Role: domain.RoleFinanceAdmin, Scope: pbk}, domain.ErrInvalidAssignee},
		{"self assign", fakeUsers{}, fakeCampuses{}, "pbkadmin", application.AssignInput{UserID: "pbkadmin", Role: domain.RoleFinanceAdmin, Scope: pbk}, domain.ErrSelfAssign},
		{"plain user cannot grant", fakeUsers{}, fakeCampuses{}, "alice", application.AssignInput{UserID: "bob", Role: domain.RoleFinanceAdmin, Scope: pbk}, domain.ErrCannotGrant},
		{"campus admin other campus", fakeUsers{}, fakeCampuses{}, "pbkadmin", application.AssignInput{UserID: "alice", Role: domain.RoleFinanceAdmin, Scope: isb}, domain.ErrCannotGrant},
		{"campus admin cannot make campus admin", fakeUsers{}, fakeCampuses{}, "pbkadmin", application.AssignInput{UserID: "alice", Role: domain.RoleCampusAdmin, Scope: pbk}, domain.ErrCannotGrant},
		{"manager cannot make sub-admin", fakeUsers{}, fakeCampuses{}, "manager", application.AssignInput{UserID: "alice", Role: domain.RoleFinanceAdmin, Scope: pbk}, domain.ErrCannotGrant},
		{"super admin not grantable", fakeUsers{}, fakeCampuses{}, "root", application.AssignInput{UserID: "alice", Role: domain.RoleSuperAdmin, Scope: uni}, domain.ErrNotGrantable},
		{"unknown role", fakeUsers{}, fakeCampuses{}, "root", application.AssignInput{UserID: "alice", Role: "dean", Scope: uni}, domain.ErrUnknownRole},
		{"scope mismatch", fakeUsers{}, fakeCampuses{}, "root", application.AssignInput{UserID: "alice", Role: domain.RoleFinanceAdmin, Scope: uni}, domain.ErrScopeMismatch},
		{"bad scope", fakeUsers{}, fakeCampuses{}, "root", application.AssignInput{UserID: "alice", Role: domain.RoleFinanceAdmin, Scope: domain.Scope{Kind: domain.ScopeCampus, CampusCode: "pbk1"}}, domain.ErrInvalidScope},
		{"user missing", fakeUsers{}, fakeCampuses{}, "root", application.AssignInput{UserID: "ghost", Role: domain.RoleFinanceAdmin, Scope: pbk}, application.ErrUserNotFound},
		{"campus missing", fakeUsers{}, fakeCampuses{}, "root", application.AssignInput{UserID: "alice", Role: domain.RoleFinanceAdmin, Scope: domain.Scope{Kind: domain.ScopeCampus, CampusCode: "LHR001"}}, application.ErrCampusNotFound},
		{"user directory error", fakeUsers{err: errDirectory}, fakeCampuses{}, "root", application.AssignInput{UserID: "alice", Role: domain.RoleFinanceAdmin, Scope: pbk}, errDirectory},
		{"campus directory error", fakeUsers{}, fakeCampuses{err: errDirectory}, "root", application.AssignInput{UserID: "alice", Role: domain.RoleFinanceAdmin, Scope: pbk}, errDirectory},
		{"second campus admin", fakeUsers{}, fakeCampuses{}, "manager", application.AssignInput{UserID: "alice", Role: domain.RoleCampusAdmin, Scope: pbk}, domain.ErrCampusAdminExists},
		{"duplicate", fakeUsers{}, fakeCampuses{}, "root", application.AssignInput{UserID: "manager", Role: domain.RoleCampusManager, Scope: uni}, domain.ErrAssignmentExists},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, tt.users, tt.campuses)
			before := len(f.store.Log())

			got, err := f.svc.Assign(context.Background(), tt.actor, tt.in)
			if !errors.Is(err, tt.want) {
				t.Fatalf("Assign err = %v, want %v", err, tt.want)
			}

			log := f.store.Log()
			if tt.want != nil {
				if len(log) != before {
					t.Fatalf("failed Assign wrote a log entry")
				}
				return
			}

			if got.ID == "" || got.UserID != tt.in.UserID || got.AssignedBy != tt.actor || !got.AssignedAt.Equal(fixedNow) {
				t.Fatalf("assignment = %+v", got)
			}

			if len(log) != before+1 {
				t.Fatalf("log entries = %d, want %d", len(log), before+1)
			}
			last := log[len(log)-1]
			if last.Action != domain.LogAssign || last.ActorID != tt.actor || last.Assignment.ID != got.ID || last.ID == got.ID {
				t.Fatalf("log entry = %+v", last)
			}
		})
	}
}

func TestRemove(t *testing.T) {
	tests := []struct {
		name  string
		actor string
		id    string
		want  error
	}{
		{"manager removes campus admin", "manager", "s-pbkadmin", nil},
		{"super removes campus manager", "root", "s-manager", nil},
		{"missing", "root", "nope", domain.ErrAssignmentNotFound},
		{"self remove", "pbkadmin", "s-pbkadmin", domain.ErrSelfAssign},
		{"plain user", "alice", "s-pbkadmin", domain.ErrCannotGrant},
		{"campus admin cannot remove manager", "pbkadmin", "s-manager", domain.ErrCannotGrant},
		{"super admin never removed", "manager", "s-root", domain.ErrNotGrantable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, fakeUsers{}, fakeCampuses{})
			ctx := context.Background()
			before := len(f.store.Log())

			err := f.svc.Remove(ctx, tt.actor, tt.id)
			if !errors.Is(err, tt.want) {
				t.Fatalf("Remove err = %v, want %v", err, tt.want)
			}

			log := f.store.Log()
			if tt.want != nil {
				if len(log) != before {
					t.Fatalf("failed Remove wrote a log entry")
				}
				return
			}

			if _, err := f.store.Get(ctx, tt.id); !errors.Is(err, domain.ErrAssignmentNotFound) {
				t.Fatalf("assignment still there: %v", err)
			}

			last := log[len(log)-1]
			if len(log) != before+1 || last.Action != domain.LogRemove || last.ActorID != tt.actor || last.Assignment.ID != tt.id || !last.At.Equal(fixedNow) {
				t.Fatalf("log entry = %+v", last)
			}
		})
	}
}

func TestAssignmentsOf(t *testing.T) {
	f := newFixture(t, fakeUsers{}, fakeCampuses{})
	ctx := context.Background()

	got, err := f.svc.AssignmentsOf(ctx, "pbkadmin")
	if err != nil || len(got) != 1 || got[0].Role != domain.RoleCampusAdmin {
		t.Fatalf("AssignmentsOf(pbkadmin) = %+v, %v", got, err)
	}

	none, err := f.svc.AssignmentsOf(ctx, "alice")
	if err != nil || len(none) != 0 {
		t.Fatalf("AssignmentsOf(alice) = %+v, %v", none, err)
	}
}
