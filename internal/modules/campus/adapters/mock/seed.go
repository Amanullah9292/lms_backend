package mock

import (
	"context"
	"fmt"

	"github.com/mac/fuuast_lms/internal/modules/campus/application"
	"github.com/mac/fuuast_lms/internal/modules/campus/domain"
)

// SeedCampuses creates the sample campuses used in mock mode, through the
// normal Create use case. The administrator password is fixed and public
// on purpose: it exists only in mock mode (MOCK_AUTH=true).
//
// PBK001 matches the campus of the seeded identity campus admin
// (campusadmin@lms.local). The campus administrator record here is the
// campus module's own record, not that identity account.
func SeedCampuses(ctx context.Context, useCases application.CampusUseCases) error {
	campuses := []application.CreateCampusInput{
		{
			Code: "PBK001",
			Name: "Mock Campus PBK",
			Location: domain.Location{
				Address: "1 Mock Road",
				City:    "Lahore",
				Region:  "Punjab",
				Country: "Pakistan",
			},
			Area:                  domain.Area{Value: 10, Unit: domain.Acres},
			Contact:               domain.Contact{Email: "pbk001@lms.local"},
			AdministratorName:     "Mock Campus Admin",
			AdministratorID:       "campusadmin@lms.local",
			AdministratorPassword: "campusadmin_pass",
		},
	}

	for _, in := range campuses {
		if _, err := useCases.Create(ctx, in); err != nil {
			return fmt.Errorf("seed campus %s: %w", in.Code, err)
		}
	}

	return nil
}
