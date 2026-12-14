package memory

import (
	"context"
	"slices"
	"sync"

	"github.com/mac/fuuast_lms/internal/modules/identity/application"
	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
)

var _ application.QualificationRepository = (*QualificationRepository)(nil)

// QualificationRepository is an in-memory
// application.QualificationRepository.
type QualificationRepository struct {
	mu     sync.RWMutex
	byUser map[domain.UserID][]domain.Qualification // in insertion order
}

// NewQualificationRepository returns an empty repository.
func NewQualificationRepository() *QualificationRepository {
	return &QualificationRepository{
		byUser: make(map[domain.UserID][]domain.Qualification),
	}
}

func (r *QualificationRepository) List(ctx context.Context, userID domain.UserID) ([]domain.Qualification, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	// Clone so callers cannot change the stored slice. Never nil.
	return append([]domain.Qualification{}, r.byUser[userID]...), nil
}

func (r *QualificationRepository) Add(ctx context.Context, q domain.Qualification) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.byUser[q.UserID] = append(r.byUser[q.UserID], q)

	return nil
}

func (r *QualificationRepository) Update(ctx context.Context, q domain.Qualification) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	list := r.byUser[q.UserID]

	i := indexOf(list, q.ID)
	if i < 0 {
		return domain.ErrQualificationNotFound
	}

	list[i] = q

	return nil
}

func (r *QualificationRepository) Delete(ctx context.Context, userID domain.UserID, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	list := r.byUser[userID]

	i := indexOf(list, id)
	if i < 0 {
		return domain.ErrQualificationNotFound
	}

	r.byUser[userID] = slices.Delete(list, i, i+1)

	return nil
}

func indexOf(list []domain.Qualification, id string) int {
	return slices.IndexFunc(list, func(q domain.Qualification) bool { return q.ID == id })
}
