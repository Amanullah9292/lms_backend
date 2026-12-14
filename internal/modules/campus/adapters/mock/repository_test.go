package mock

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mac/fuuast_lms/internal/modules/campus/domain"
)

func campusAndAdmin(code, adminID string) (domain.Campus, domain.CampusAdministrator) {
	campus := domain.Campus{
		Code:   code,
		Name:   "Campus " + code,
		Status: domain.StatusActive,
	}

	admin := domain.CampusAdministrator{
		ID:         "admin-" + code,
		CampusCode: code,
		Name:       "Admin",
		AdminID:    adminID,
	}

	return campus, admin
}

func mustCreate(t *testing.T, r *Repository, code, adminID string) {
	t.Helper()

	campus, admin := campusAndAdmin(code, adminID)

	if _, err := r.Create(context.Background(), campus, admin); err != nil {
		t.Fatalf("create %s: %v", code, err)
	}
}

func TestCreateConflicts(t *testing.T) {
	r := NewRepository()
	ctx := context.Background()
	mustCreate(t, r, "PBK001", "admin.pbk")

	campus, admin := campusAndAdmin("PBK001", "other.admin")
	if _, err := r.Create(ctx, campus, admin); !errors.Is(err, domain.ErrCampusCodeConflict) {
		t.Errorf("duplicate code: err = %v, want ErrCampusCodeConflict", err)
	}

	// Admin IDs are unique ignoring case.
	campus, admin = campusAndAdmin("ISB001", "ADMIN.PBK")
	if _, err := r.Create(ctx, campus, admin); !errors.Is(err, domain.ErrAdminIDConflict) {
		t.Errorf("duplicate admin id: err = %v, want ErrAdminIDConflict", err)
	}

	campus, admin = campusAndAdmin("ISB001", "admin.isb")
	admin.CampusCode = "PBK001"
	if _, err := r.Create(ctx, campus, admin); !errors.Is(err, domain.ErrInvalidAdmin) {
		t.Errorf("admin for other campus: err = %v, want ErrInvalidAdmin", err)
	}
}

func TestSetStatus(t *testing.T) {
	r := NewRepository()
	ctx := context.Background()
	mustCreate(t, r, "PBK001", "admin.pbk")

	at := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)

	record, err := r.SetStatus(ctx, "PBK001", domain.StatusInactive, at)
	if err != nil {
		t.Fatalf("deactivate: %v", err)
	}

	if record.Campus.Status != domain.StatusInactive || !record.Campus.UpdatedAt.Equal(at) {
		t.Fatalf("got status %q at %v", record.Campus.Status, record.Campus.UpdatedAt)
	}

	// Same status: unchanged, UpdatedAt kept.
	later := at.Add(time.Hour)

	record, err = r.SetStatus(ctx, "PBK001", domain.StatusInactive, later)
	if err != nil {
		t.Fatalf("deactivate twice: %v", err)
	}

	if !record.Campus.UpdatedAt.Equal(at) {
		t.Errorf("UpdatedAt = %v, want %v", record.Campus.UpdatedAt, at)
	}

	if _, err := r.SetStatus(ctx, "PBK001", domain.Status("deleted"), later); !errors.Is(err, domain.ErrInvalidCampus) {
		t.Errorf("unknown status: err = %v, want ErrInvalidCampus", err)
	}

	if _, err := r.SetStatus(ctx, "ISB001", domain.StatusActive, later); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("missing: err = %v, want ErrNotFound", err)
	}
}

func TestUpdateInactive(t *testing.T) {
	r := NewRepository()
	ctx := context.Background()
	mustCreate(t, r, "PBK001", "admin.pbk")

	at := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	name := "New Name"

	if _, err := r.SetStatus(ctx, "PBK001", domain.StatusInactive, at); err != nil {
		t.Fatalf("deactivate: %v", err)
	}

	if _, err := r.Update(ctx, "PBK001", domain.CampusUpdate{Name: &name}, at); !errors.Is(err, domain.ErrCampusInactive) {
		t.Fatalf("update inactive: err = %v, want ErrCampusInactive", err)
	}

	record, err := r.GetByCode(ctx, "PBK001")
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if record.Campus.Name == name {
		t.Fatal("inactive campus was changed")
	}
}

func TestListIncludesInactiveSortedByCode(t *testing.T) {
	r := NewRepository()
	ctx := context.Background()
	mustCreate(t, r, "QTA001", "admin.qta")
	mustCreate(t, r, "ISB001", "admin.isb")
	mustCreate(t, r, "PBK001", "admin.pbk")

	if _, err := r.SetStatus(ctx, "ISB001", domain.StatusInactive, time.Now()); err != nil {
		t.Fatalf("deactivate: %v", err)
	}

	items, total, err := r.List(ctx, 0, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	if total != 3 || len(items) != 3 {
		t.Fatalf("total %d, items %d, want 3 and 3", total, len(items))
	}

	want := []string{"ISB001", "PBK001", "QTA001"}
	for i, code := range want {
		if items[i].Campus.Code != code {
			t.Errorf("items[%d] = %s, want %s", i, items[i].Campus.Code, code)
		}
	}

	if items[0].Campus.Status != domain.StatusInactive {
		t.Errorf("ISB001 status = %q, want inactive", items[0].Campus.Status)
	}
}
