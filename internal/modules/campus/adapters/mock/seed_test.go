package mock_test

import (
	"context"
	"errors"
	"testing"

	"github.com/mac/fuuast_lms/internal/modules/campus/adapters/mock"
	"github.com/mac/fuuast_lms/internal/modules/campus/application"
	"github.com/mac/fuuast_lms/internal/modules/campus/domain"
)

func TestSeedCampuses(t *testing.T) {
	ctx := context.Background()
	service := application.NewService(mock.NewRepository(), mock.NewPasswordHasher())

	if err := mock.SeedCampuses(ctx, service); err != nil {
		t.Fatalf("SeedCampuses: %v", err)
	}

	record, err := service.GetByCode(ctx, "PBK001")
	if err != nil {
		t.Fatalf("GetByCode: %v", err)
	}
	if record.Campus.Status != domain.StatusActive {
		t.Fatalf("status = %q, want active", record.Campus.Status)
	}

	// Seeding twice fails: the code already exists.
	if err := mock.SeedCampuses(ctx, service); !errors.Is(err, domain.ErrCampusCodeConflict) {
		t.Fatalf("second seed err = %v, want ErrCampusCodeConflict", err)
	}
}
