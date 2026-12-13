package application

import (
	"context"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/mac/fuuast_lms/internal/modules/campus/domain"
)

type Service struct {
	repository     CampusRepository
	passwordHasher PasswordHasher
}

func NewService(
	repository CampusRepository,
	passwordHasher PasswordHasher,
) *Service {
	return &Service{
		repository:     repository,
		passwordHasher: passwordHasher,
	}
}

var _ CampusUseCases = (*Service)(nil)

// Create provisions a campus and its primary administrator.
func (s *Service) Create(
	ctx context.Context,
	input CreateCampusInput,
) (domain.CampusRecord, error) {

	// Validate and normalize campus information.
	campus := domain.Campus{
		ID:       uuid.NewString(),
		Code:     input.Code,
		Name:     input.Name,
		Location: input.Location,
		Area:     input.Area,
		Contact:  input.Contact,
	}

	campus, err := domain.NormalizeAndValidateCampus(campus)
	if err != nil {
		return domain.CampusRecord{}, err
	}

	// Validate administrator identity.
	adminName, adminID, err :=
		domain.NormalizeAndValidateAdministrator(
			input.AdministratorName,
			input.AdministratorID,
		)
	if err != nil {
		return domain.CampusRecord{}, err
	}

	// Password validation.
	password := input.AdministratorPassword
	passwordLength := utf8.RuneCountInString(password)

	if passwordLength < 12 || passwordLength > 128 {
		return domain.CampusRecord{}, domain.ErrInvalidAdmin
	}

	// Hash the password before passing it to persistence.
	passwordHash, err := s.passwordHasher.HashPassword(ctx, password)
	if err != nil {
		return domain.CampusRecord{}, fmt.Errorf(
			"hash administrator password: %w",
			err,
		)
	}

	if passwordHash == "" {
		return domain.CampusRecord{}, fmt.Errorf(
			"password hasher returned an empty hash",
		)
	}

	now := time.Now().UTC()

	campus.CreatedAt = now
	campus.UpdatedAt = now

	administrator := domain.CampusAdministrator{
		ID:           uuid.NewString(),
		CampusID:     campus.ID,
		Name:         adminName,
		AdminID:      adminID,
		PasswordHash: passwordHash,
		CreatedAt:    now,
	}

	// One repository operation: campus + administrator.
	return s.repository.Create(ctx, campus, administrator)
}

// List returns a paginated campus collection.
func (s *Service) List(
	ctx context.Context,
	page int,
	pageSize int,
) (CampusPage, error) {

	if page < 1 || pageSize < 1 || pageSize > 100 {
		return CampusPage{}, domain.ErrInvalidCampus
	}

	maxInt := int(^uint(0) >> 1)

	if page-1 > maxInt/pageSize {
		return CampusPage{}, domain.ErrInvalidCampus
	}

	offset := (page - 1) * pageSize

	items, total, err := s.repository.List(ctx, offset, pageSize)
	if err != nil {
		return CampusPage{}, fmt.Errorf("list campuses: %w", err)
	}

	return CampusPage{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// GetByID retrieves a campus and its primary administrator.
func (s *Service) GetByID(
	ctx context.Context,
	id string,
) (domain.CampusRecord, error) {

	if _, err := uuid.Parse(id); err != nil {
		return domain.CampusRecord{}, domain.ErrInvalidID
	}

	return s.repository.GetByID(ctx, id)
}

// Update changes campus details without changing its code
// or primary administrator identity.
func (s *Service) Update(
	ctx context.Context,
	id string,
	update domain.CampusUpdate,
) (domain.CampusRecord, error) {

	if _, err := uuid.Parse(id); err != nil {
		return domain.CampusRecord{}, domain.ErrInvalidID
	}

	validated, err := domain.ValidateUpdate(update)
	if err != nil {
		return domain.CampusRecord{}, err
	}

	return s.repository.Update(
		ctx,
		id,
		validated,
		time.Now().UTC(),
	)
}
