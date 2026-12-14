package mock

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mac/fuuast_lms/internal/modules/campus/application"
	"github.com/mac/fuuast_lms/internal/modules/campus/domain"
)

// Repository is an in-memory CampusRepository. Campuses are keyed by
// their code, so the code map is also the code uniqueness index.
type Repository struct {
	mu sync.RWMutex

	// Keyed by campus code.
	campuses map[string]domain.Campus

	// Exactly one primary administrator per campus, keyed by campus code.
	administrators map[string]domain.CampusAdministrator

	// University-wide administrator ID index: lowercased admin ID → code.
	adminIDIndex map[string]string
}

func NewRepository() *Repository {
	return &Repository{
		campuses:       make(map[string]domain.Campus),
		administrators: make(map[string]domain.CampusAdministrator),
		adminIDIndex:   make(map[string]string),
	}
}

var _ application.CampusRepository = (*Repository)(nil)

func (r *Repository) Create(
	ctx context.Context,
	campus domain.Campus,
	administrator domain.CampusAdministrator,
) (domain.CampusRecord, error) {

	if err := ctx.Err(); err != nil {
		return domain.CampusRecord{}, err
	}

	if administrator.CampusCode != campus.Code {
		return domain.CampusRecord{}, domain.ErrInvalidAdmin
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.campuses[campus.Code]; exists {
		return domain.CampusRecord{}, domain.ErrCampusCodeConflict
	}

	adminKey := strings.ToLower(administrator.AdminID)

	if _, exists := r.adminIDIndex[adminKey]; exists {
		return domain.CampusRecord{}, domain.ErrAdminIDConflict
	}

	// All checks have passed.
	// Store both records while holding the same lock.
	r.campuses[campus.Code] = campus
	r.administrators[campus.Code] = administrator
	r.adminIDIndex[adminKey] = campus.Code

	return domain.CampusRecord{
		Campus:        campus,
		Administrator: administrator,
	}, nil
}

// List returns active and inactive campuses, sorted by code.
func (r *Repository) List(
	ctx context.Context,
	offset int,
	limit int,
) ([]domain.CampusRecord, int, error) {

	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]domain.CampusRecord, 0, len(r.campuses))

	for code, campus := range r.campuses {
		administrator, exists := r.administrators[code]
		if !exists {
			continue
		}

		items = append(items, domain.CampusRecord{
			Campus:        campus,
			Administrator: administrator,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].Campus.Code < items[j].Campus.Code
	})

	total := len(items)

	if offset >= total {
		return []domain.CampusRecord{}, total, nil
	}

	end := offset + limit
	if end > total {
		end = total
	}

	return items[offset:end], total, nil
}

func (r *Repository) GetByCode(
	ctx context.Context,
	code string,
) (domain.CampusRecord, error) {

	if err := ctx.Err(); err != nil {
		return domain.CampusRecord{}, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.record(code)
}

func (r *Repository) Update(
	ctx context.Context,
	code string,
	update domain.CampusUpdate,
	updatedAt time.Time,
) (domain.CampusRecord, error) {

	if err := ctx.Err(); err != nil {
		return domain.CampusRecord{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	record, err := r.record(code)
	if err != nil {
		return domain.CampusRecord{}, err
	}

	campus := record.Campus

	if campus.Status == domain.StatusInactive {
		return domain.CampusRecord{}, domain.ErrCampusInactive
	}

	if update.Name != nil {
		campus.Name = *update.Name
	}

	if update.Location != nil {
		campus.Location = *update.Location
	}

	if update.Area != nil {
		campus.Area = *update.Area
	}

	if update.Contact != nil {
		if update.Contact.Email != nil {
			campus.Contact.Email = *update.Contact.Email
		}

		if update.Contact.Phone != nil {
			campus.Contact.Phone = *update.Contact.Phone
		}
	}

	campus.UpdatedAt = updatedAt

	r.campuses[code] = campus

	return domain.CampusRecord{
		Campus:        campus,
		Administrator: record.Administrator,
	}, nil
}

func (r *Repository) SetStatus(
	ctx context.Context,
	code string,
	status domain.Status,
	updatedAt time.Time,
) (domain.CampusRecord, error) {

	if err := ctx.Err(); err != nil {
		return domain.CampusRecord{}, err
	}

	switch status {
	case domain.StatusActive, domain.StatusInactive:
	default:
		return domain.CampusRecord{}, domain.ErrInvalidCampus
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	record, err := r.record(code)
	if err != nil {
		return domain.CampusRecord{}, err
	}

	// Same status: nothing changes, not even UpdatedAt.
	if record.Campus.Status == status {
		return record, nil
	}

	record.Campus.Status = status
	record.Campus.UpdatedAt = updatedAt

	r.campuses[code] = record.Campus

	return record, nil
}

// record must be called with r.mu held.
func (r *Repository) record(code string) (domain.CampusRecord, error) {
	campus, exists := r.campuses[code]
	if !exists {
		return domain.CampusRecord{}, domain.ErrNotFound
	}

	administrator, exists := r.administrators[code]
	if !exists {
		return domain.CampusRecord{}, domain.ErrNotFound
	}

	return domain.CampusRecord{
		Campus:        campus,
		Administrator: administrator,
	}, nil
}
