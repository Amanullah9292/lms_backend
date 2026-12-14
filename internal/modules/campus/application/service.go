package application

import (
	"context"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/mac/fuuast_lms/internal/modules/campus/domain"
	"github.com/mac/fuuast_lms/internal/platform/authctx"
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
		Code:     input.Code,
		Name:     input.Name,
		Status:   domain.StatusActive,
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
		CampusCode:   campus.Code,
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

// GetByCode retrieves a campus and its primary administrator.
func (s *Service) GetByCode(
	ctx context.Context,
	code string,
) (domain.CampusRecord, error) {

	if err := domain.ValidateCode(code); err != nil {
		return domain.CampusRecord{}, err
	}

	return s.repository.GetByCode(ctx, code)
}

// Update changes campus details without changing its code
// or primary administrator identity. Inactive campuses cannot be updated.
// A super admin may update any campus; a campus admin only its own.
func (s *Service) Update(
	ctx context.Context,
	actor authctx.Principal,
	code string,
	update domain.CampusUpdate,
) (domain.CampusRecord, error) {

	if err := domain.ValidateCode(code); err != nil {
		return domain.CampusRecord{}, err
	}

	if !canUpdate(actor, code) {
		return domain.CampusRecord{}, ErrForbidden
	}

	validated, err := domain.ValidateUpdate(update)
	if err != nil {
		return domain.CampusRecord{}, err
	}

	return s.repository.Update(
		ctx,
		code,
		validated,
		time.Now().UTC(),
	)
}

// canUpdate is the own-campus rule.
func canUpdate(actor authctx.Principal, code string) bool {
	switch actor.Type {
	case authctx.TypeSuperAdmin:
		return true
	case authctx.TypeCampusAdmin:
		return actor.CampusCode != "" && actor.CampusCode == code
	default:
		return false
	}
}

// Deactivate marks the campus inactive. Its details are kept.
// Deactivating an inactive campus is not an error.
func (s *Service) Deactivate(
	ctx context.Context,
	code string,
) (domain.CampusRecord, error) {
	return s.setStatus(ctx, code, domain.StatusInactive)
}

// Activate makes the campus active again with its previous details.
// Activating an active campus is not an error.
func (s *Service) Activate(
	ctx context.Context,
	code string,
) (domain.CampusRecord, error) {
	return s.setStatus(ctx, code, domain.StatusActive)
}

func (s *Service) setStatus(
	ctx context.Context,
	code string,
	status domain.Status,
) (domain.CampusRecord, error) {

	if err := domain.ValidateCode(code); err != nil {
		return domain.CampusRecord{}, err
	}

	return s.repository.SetStatus(ctx, code, status, time.Now().UTC())
}
