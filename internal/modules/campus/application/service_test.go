package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/mac/fuuast_lms/internal/modules/campus/adapters/mock"
	"github.com/mac/fuuast_lms/internal/modules/campus/application"
	"github.com/mac/fuuast_lms/internal/modules/campus/domain"
	"github.com/mac/fuuast_lms/internal/platform/authctx"
)

var superAdmin = authctx.Principal{UserID: "u-super", Type: authctx.TypeSuperAdmin}

func newService() *application.Service {
	return application.NewService(mock.NewRepository(), mock.NewPasswordHasher())
}

func createInput(code, adminID string) application.CreateCampusInput {
	return application.CreateCampusInput{
		Code: code,
		Name: "Peshawar Campus",
		Location: domain.Location{
			Address: "Main Road",
			City:    "Peshawar",
			Region:  "KP",
			Country: "Pakistan",
		},
		Area:                  domain.Area{Value: 10, Unit: domain.Acres},
		AdministratorName:     "Campus Admin",
		AdministratorID:       adminID,
		AdministratorPassword: "a-long-mock-password",
	}
}

func mustCreate(t *testing.T, s *application.Service, code, adminID string) domain.CampusRecord {
	t.Helper()

	record, err := s.Create(context.Background(), createInput(code, adminID))
	if err != nil {
		t.Fatalf("create %s: %v", code, err)
	}

	return record
}

func TestCreate(t *testing.T) {
	s := newService()

	record := mustCreate(t, s, "PBK001", "admin.pbk")

	if record.Campus.Code != "PBK001" {
		t.Errorf("code = %q, want PBK001", record.Campus.Code)
	}

	if record.Campus.Status != domain.StatusActive {
		t.Errorf("status = %q, want active", record.Campus.Status)
	}

	if record.Administrator.CampusCode != "PBK001" {
		t.Errorf("admin campusCode = %q, want PBK001", record.Administrator.CampusCode)
	}

	if record.Administrator.ID == "" {
		t.Error("administrator ID is empty")
	}
}

func TestCreateRejects(t *testing.T) {
	tests := []struct {
		name    string
		code    string
		adminID string
		want    error
	}{
		{"lowercase code", "pbk002", "admin.two", domain.ErrInvalidCampus},
		{"bad pattern", "PB-002", "admin.two", domain.ErrInvalidCampus},
		{"duplicate code", "PBK001", "admin.two", domain.ErrCampusCodeConflict},
		{"duplicate admin id", "PBK002", "admin.pbk", domain.ErrAdminIDConflict},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := newService()
			mustCreate(t, s, "PBK001", "admin.pbk")

			_, err := s.Create(context.Background(), createInput(tc.code, tc.adminID))
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestGetByCode(t *testing.T) {
	s := newService()
	mustCreate(t, s, "PBK001", "admin.pbk")
	ctx := context.Background()

	record, err := s.GetByCode(ctx, "PBK001")
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if record.Campus.Code != "PBK001" {
		t.Errorf("code = %q, want PBK001", record.Campus.Code)
	}

	if _, err := s.GetByCode(ctx, "pbk001"); !errors.Is(err, domain.ErrInvalidID) {
		t.Errorf("lowercase: err = %v, want ErrInvalidID", err)
	}

	if _, err := s.GetByCode(ctx, "ISB001"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("missing: err = %v, want ErrNotFound", err)
	}
}

func TestUpdate(t *testing.T) {
	s := newService()
	mustCreate(t, s, "PBK001", "admin.pbk")
	ctx := context.Background()

	name := "Renamed Campus"

	record, err := s.Update(ctx, superAdmin, "PBK001", domain.CampusUpdate{Name: &name})
	if err != nil {
		t.Fatalf("update: %v", err)
	}

	if record.Campus.Name != name {
		t.Errorf("name = %q, want %q", record.Campus.Name, name)
	}

	if record.Campus.Code != "PBK001" {
		t.Errorf("rename changed code to %q", record.Campus.Code)
	}

	if _, err := s.Update(ctx, superAdmin, "bad", domain.CampusUpdate{Name: &name}); !errors.Is(err, domain.ErrInvalidID) {
		t.Errorf("bad code: err = %v, want ErrInvalidID", err)
	}
}

func TestDeactivateAndActivate(t *testing.T) {
	s := newService()
	created := mustCreate(t, s, "PBK001", "admin.pbk")
	ctx := context.Background()

	inactive, err := s.Deactivate(ctx, "PBK001")
	if err != nil {
		t.Fatalf("deactivate: %v", err)
	}

	if inactive.Campus.Status != domain.StatusInactive {
		t.Fatalf("status = %q, want inactive", inactive.Campus.Status)
	}

	// Still visible, with its status.
	got, err := s.GetByCode(ctx, "PBK001")
	if err != nil || got.Campus.Status != domain.StatusInactive {
		t.Fatalf("get inactive: status %q, err %v", got.Campus.Status, err)
	}

	page, err := s.List(ctx, 1, 20)
	if err != nil || page.Total != 1 || page.Items[0].Campus.Status != domain.StatusInactive {
		t.Fatalf("list inactive: %+v, err %v", page, err)
	}

	// Inactive campuses cannot be updated.
	name := "Renamed Campus"
	if _, err := s.Update(ctx, superAdmin, "PBK001", domain.CampusUpdate{Name: &name}); !errors.Is(err, domain.ErrCampusInactive) {
		t.Fatalf("update inactive: err = %v, want ErrCampusInactive", err)
	}

	// Deactivating twice is not an error and changes nothing.
	again, err := s.Deactivate(ctx, "PBK001")
	if err != nil {
		t.Fatalf("deactivate twice: %v", err)
	}

	if !again.Campus.UpdatedAt.Equal(inactive.Campus.UpdatedAt) {
		t.Error("deactivate twice changed UpdatedAt")
	}

	// Activation brings back the previous details.
	active, err := s.Activate(ctx, "PBK001")
	if err != nil {
		t.Fatalf("activate: %v", err)
	}

	if active.Campus.Status != domain.StatusActive {
		t.Fatalf("status = %q, want active", active.Campus.Status)
	}

	if active.Campus.Name != created.Campus.Name ||
		active.Campus.Location != created.Campus.Location ||
		active.Campus.Area != created.Campus.Area ||
		active.Administrator != created.Administrator {
		t.Fatal("activate did not keep previous details")
	}

	if _, err := s.Activate(ctx, "PBK001"); err != nil {
		t.Fatalf("activate twice: %v", err)
	}

	if _, err := s.Update(ctx, superAdmin, "PBK001", domain.CampusUpdate{Name: &name}); err != nil {
		t.Fatalf("update after activate: %v", err)
	}
}

func TestStatusChangeRejects(t *testing.T) {
	s := newService()
	ctx := context.Background()

	if _, err := s.Deactivate(ctx, "pbk001"); !errors.Is(err, domain.ErrInvalidID) {
		t.Errorf("deactivate lowercase: err = %v, want ErrInvalidID", err)
	}

	if _, err := s.Activate(ctx, "ISB001"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("activate missing: err = %v, want ErrNotFound", err)
	}
}

func TestUpdateOwnCampusRule(t *testing.T) {
	s := newService()
	mustCreate(t, s, "PBK001", "admin.pbk")
	mustCreate(t, s, "ISB001", "admin.isb")
	ctx := context.Background()
	name := "Renamed Campus"

	pbkAdmin := authctx.Principal{UserID: "u-1", Type: authctx.TypeCampusAdmin, CampusCode: "PBK001"}

	tests := []struct {
		name  string
		actor authctx.Principal
		code  string
		want  error
	}{
		{"super admin any campus", superAdmin, "ISB001", nil},
		{"campus admin own campus", pbkAdmin, "PBK001", nil},
		{"campus admin other campus", pbkAdmin, "ISB001", application.ErrForbidden},
		{"campus admin without campus", authctx.Principal{UserID: "u-2", Type: authctx.TypeCampusAdmin}, "PBK001", application.ErrForbidden},
		{"student", authctx.Principal{UserID: "u-3", Type: authctx.TypeStudent}, "PBK001", application.ErrForbidden},
		{"no actor", authctx.Principal{}, "PBK001", application.ErrForbidden},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := s.Update(ctx, tc.actor, tc.code, domain.CampusUpdate{Name: &name})
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}
