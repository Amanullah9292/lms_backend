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

type Repository struct {
	mu sync.RWMutex

	campuses map[string]domain.Campus

	// Exactly one primary administrator per campus initially.
	administrators map[string]domain.CampusAdministrator

	// University-wide uniqueness indexes.
	campusCodeIndex map[string]string
	adminIDIndex    map[string]string
}

func NewRepository() *Repository {
	return &Repository{
		campuses:        make(map[string]domain.Campus),
		administrators:  make(map[string]domain.CampusAdministrator),
		campusCodeIndex: make(map[string]string),
		adminIDIndex:    make(map[string]string),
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

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.campuses[campus.ID]; exists {
		return domain.CampusRecord{}, domain.ErrInvalidCampus
	}

	if administrator.CampusID != campus.ID {
		return domain.CampusRecord{}, domain.ErrInvalidAdmin
	}

	codeKey := strings.ToUpper(campus.Code)
	adminKey := strings.ToLower(administrator.AdminID)

	if _, exists := r.campusCodeIndex[codeKey]; exists {
		return domain.CampusRecord{}, domain.ErrCampusCodeConflict
	}

	if _, exists := r.adminIDIndex[adminKey]; exists {
		return domain.CampusRecord{}, domain.ErrAdminIDConflict
	}

	if _, exists := r.administrators[campus.ID]; exists {
		return domain.CampusRecord{}, domain.ErrInvalidAdmin
	}

	// All validation and uniqueness checks have passed.
	// Store both records while holding the same lock.
	r.campuses[campus.ID] = campus
	r.administrators[campus.ID] = administrator
	r.campusCodeIndex[codeKey] = campus.ID
	r.adminIDIndex[adminKey] = campus.ID

	return domain.CampusRecord{
		Campus:        campus,
		Administrator: administrator,
	}, nil
}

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

	for id, campus := range r.campuses {
		administrator, exists := r.administrators[id]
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

func (r *Repository) GetByID(
	ctx context.Context,
	id string,
) (domain.CampusRecord, error) {

	if err := ctx.Err(); err != nil {
		return domain.CampusRecord{}, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	campus, exists := r.campuses[id]
	if !exists {
		return domain.CampusRecord{}, domain.ErrNotFound
	}

	administrator, exists := r.administrators[id]
	if !exists {
		return domain.CampusRecord{}, domain.ErrNotFound
	}

	return domain.CampusRecord{
		Campus:        campus,
		Administrator: administrator,
	}, nil
}

func (r *Repository) Update(
	ctx context.Context,
	id string,
	update domain.CampusUpdate,
	updatedAt time.Time,
) (domain.CampusRecord, error) {

	if err := ctx.Err(); err != nil {
		return domain.CampusRecord{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	campus, exists := r.campuses[id]
	if !exists {
		return domain.CampusRecord{}, domain.ErrNotFound
	}

	administrator, exists := r.administrators[id]
	if !exists {
		return domain.CampusRecord{}, domain.ErrNotFound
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

	r.campuses[id] = campus

	return domain.CampusRecord{
		Campus:        campus,
		Administrator: administrator,
	}, nil
}
