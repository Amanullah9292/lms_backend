package application

import (
	"context"
	"errors"
	"time"

	"github.com/mac/fuuast_lms/internal/modules/campus/domain"
	"github.com/mac/fuuast_lms/internal/platform/authctx"
)

// ErrForbidden means the actor may not change this campus.
var ErrForbidden = errors.New("not allowed to change this campus")

// CampusRepository owns campus and primary administrator persistence.
// Campuses are keyed by their code.
//
// Create must persist both records atomically.
// Administrator IDs and campus codes are university-wide unique.
// Inactive campuses are still returned by List and GetByCode.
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

	GetByCode(
		ctx context.Context,
		code string,
	) (domain.CampusRecord, error)

	// Update returns domain.ErrCampusInactive when the campus is
	// inactive. The status check and the change happen atomically.
	Update(
		ctx context.Context,
		code string,
		update domain.CampusUpdate,
		updatedAt time.Time,
	) (domain.CampusRecord, error)

	// SetStatus changes the campus status. Setting the status the campus
	// already has is not an error and leaves the record unchanged.
	SetStatus(
		ctx context.Context,
		code string,
		status domain.Status,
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

	GetByCode(
		ctx context.Context,
		code string,
	) (domain.CampusRecord, error)

	// Update returns ErrForbidden unless actor is a super admin or the
	// campus admin of this campus.
	Update(
		ctx context.Context,
		actor authctx.Principal,
		code string,
		update domain.CampusUpdate,
	) (domain.CampusRecord, error)

	// Deactivate marks the campus inactive and keeps its details.
	Deactivate(
		ctx context.Context,
		code string,
	) (domain.CampusRecord, error)

	// Activate makes an inactive campus active again.
	Activate(
		ctx context.Context,
		code string,
	) (domain.CampusRecord, error)
}
