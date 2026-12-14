package memory_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/mac/fuuast_lms/internal/modules/access/adapters/memory"
	"github.com/mac/fuuast_lms/internal/modules/access/domain"
)

var pbk = domain.Scope{Kind: domain.ScopeCampus, CampusCode: "PBK001"}

func assignment(id, user string, role domain.RoleID, scope domain.Scope) domain.RoleAssignment {
	return domain.RoleAssignment{ID: id, UserID: user, Role: role, Scope: scope, AssignedBy: "boss", AssignedAt: time.Now()}
}

func logFor(a domain.RoleAssignment, action domain.LogAction) domain.AssignmentLog {
	return domain.AssignmentLog{ID: "log-" + a.ID, Action: action, Assignment: a, ActorID: "boss", At: time.Now()}
}

func add(t *testing.T, s *memory.Store, a domain.RoleAssignment) error {
	t.Helper()
	return s.Add(context.Background(), a, logFor(a, domain.LogAssign))
}

func TestAddAndRead(t *testing.T) {
	ctx := context.Background()
	s := memory.NewStore()

	a := assignment("a1", "u1", domain.RoleFinanceAdmin, pbk)
	if err := add(t, s, a); err != nil {
		t.Fatalf("Add: %v", err)
	}

	got, err := s.Get(ctx, "a1")
	if err != nil || got.UserID != "u1" {
		t.Fatalf("Get = %+v, %v", got, err)
	}

	list, err := s.ForUser(ctx, "u1")
	if err != nil || len(list) != 1 {
		t.Fatalf("ForUser = %v, %v", list, err)
	}

	none, err := s.ForUser(ctx, "nobody")
	if err != nil || none == nil || len(none) != 0 {
		t.Fatalf("ForUser(nobody) = %#v, %v; want empty non-nil", none, err)
	}

	if _, err := s.Get(ctx, "missing"); !errors.Is(err, domain.ErrAssignmentNotFound) {
		t.Fatalf("Get(missing) err = %v", err)
	}

	if log := s.Log(); len(log) != 1 || log[0].Action != domain.LogAssign {
		t.Fatalf("Log = %+v", log)
	}
}

func TestAddRules(t *testing.T) {
	isb := domain.Scope{Kind: domain.ScopeCampus, CampusCode: "ISB001"}

	tests := []struct {
		name string
		next domain.RoleAssignment
		want error
	}{
		{"duplicate", assignment("a2", "u1", domain.RoleCampusAdmin, pbk), domain.ErrAssignmentExists},
		{"second campus admin", assignment("a2", "u2", domain.RoleCampusAdmin, pbk), domain.ErrCampusAdminExists},
		{"campus admin other campus", assignment("a2", "u2", domain.RoleCampusAdmin, isb), nil},
		{"other role same campus", assignment("a2", "u2", domain.RoleFinanceAdmin, pbk), nil},
		{"same user other role", assignment("a2", "u1", domain.RoleFinanceAdmin, pbk), nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := memory.NewStore()
			if err := add(t, s, assignment("a1", "u1", domain.RoleCampusAdmin, pbk)); err != nil {
				t.Fatalf("first Add: %v", err)
			}

			err := add(t, s, tt.next)
			if !errors.Is(err, tt.want) {
				t.Fatalf("Add err = %v, want %v", err, tt.want)
			}

			wantLog := 1
			if tt.want == nil {
				wantLog = 2
			}
			if n := len(s.Log()); n != wantLog {
				t.Fatalf("log entries = %d, want %d", n, wantLog)
			}
		})
	}
}

func TestRemove(t *testing.T) {
	ctx := context.Background()
	s := memory.NewStore()
	a := assignment("a1", "u1", domain.RoleCampusAdmin, pbk)
	if err := add(t, s, a); err != nil {
		t.Fatal(err)
	}

	if err := s.Remove(ctx, "a1", logFor(a, domain.LogRemove)); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	if _, err := s.Get(ctx, "a1"); !errors.Is(err, domain.ErrAssignmentNotFound) {
		t.Fatalf("Get after Remove err = %v", err)
	}

	if err := s.Remove(ctx, "a1", logFor(a, domain.LogRemove)); !errors.Is(err, domain.ErrAssignmentNotFound) {
		t.Fatalf("second Remove err = %v", err)
	}

	log := s.Log()
	if len(log) != 2 || log[1].Action != domain.LogRemove {
		t.Fatalf("Log = %+v", log)
	}

	// The campus admin slot is free again.
	if err := add(t, s, assignment("a2", "u2", domain.RoleCampusAdmin, pbk)); err != nil {
		t.Fatalf("Add after Remove: %v", err)
	}
}

func TestOneCampusAdminUnderRace(t *testing.T) {
	s := memory.NewStore()

	const n = 20
	var wg sync.WaitGroup
	errs := make(chan error, n)

	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			a := assignment(fmt.Sprintf("a%d", i), fmt.Sprintf("u%d", i), domain.RoleCampusAdmin, pbk)
			errs <- add(t, s, a)
		}()
	}

	wg.Wait()
	close(errs)

	wins := 0
	for err := range errs {
		switch {
		case err == nil:
			wins++
		case !errors.Is(err, domain.ErrCampusAdminExists):
			t.Fatalf("unexpected err: %v", err)
		}
	}

	if wins != 1 {
		t.Fatalf("wins = %d, want 1", wins)
	}
}
