package application

import (
	"context"
	"time"

	"github.com/mac/fuuast_lms/internal/modules/campus/domain"
)

// CampusRepository owns campus and primary administrator persistence.
//
// Create must persist both records atomically.
// Administrator IDs and campus codes are university-wide unique.
type CampusRepository interface {
	Create(
		ctx context.Context,
		campus domain.Campus,
		administrator domain.CampusAdministrator,
	) (domain.CampusRecord, error)

	List(
		ctx context.Context,
		offset int,
		limit int,
	) ([]domain.CampusRecord, int, error)

	GetByID(
		ctx context.Context,
		id string,
	) (domain.CampusRecord, error)

	Update(
		ctx context.Context,
		id string,
		update domain.CampusUpdate,
		updatedAt time.Time,
	) (domain.CampusRecord, error)
}

// PasswordHasher abstracts the password hashing implementation.
type PasswordHasher interface {
	HashPassword(
		ctx context.Context,
		password string,
	) (string, error)
}

type CreateCampusInput struct {
	Code     string
	Name     string
	Location domain.Location
	Area     domain.Area
	Contact  domain.Contact

	AdministratorName     string
	AdministratorID       string
	AdministratorPassword string
}

type CampusPage struct {
	Items    []domain.CampusRecord
	Total    int
	Page     int
	PageSize int
}

// CampusUseCases is the inbound application port consumed by HTTP.
type CampusUseCases interface {
	Create(
		ctx context.Context,
		input CreateCampusInput,
	) (domain.CampusRecord, error)

	List(
		ctx context.Context,
		page int,
		pageSize int,
	) (CampusPage, error)

	GetByID(
		ctx context.Context,
		id string,
	) (domain.CampusRecord, error)

	Update(
		ctx context.Context,
		id string,
		update domain.CampusUpdate,
	) (domain.CampusRecord, error)
}
