package application

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
)

var _ ProfileUseCases = (*ProfileService)(nil)

// ProfileService implements ProfileUseCases.
type ProfileService struct {
	users UserRepository
	quals QualificationRepository
	now   func() time.Time
	newID func() string
}

// NewProfileService wires the service. now and newID may be nil; they
// default to time.Now and uuid.NewString.
func NewProfileService(
	users UserRepository,
	quals QualificationRepository,
	now func() time.Time,
	newID func() string,
) *ProfileService {
	if now == nil {
		now = time.Now
	}
	if newID == nil {
		newID = uuid.NewString
	}

	return &ProfileService{users: users, quals: quals, now: now, newID: newID}
}

func (s *ProfileService) GetMe(ctx context.Context, id domain.UserID) (Me, error) {
	user, profile, err := s.users.GetByID(ctx, id)
	if err != nil {
		return Me{}, fmt.Errorf("get user: %w", err)
	}

	qs, err := s.quals.List(ctx, id)
	if err != nil {
		return Me{}, fmt.Errorf("list qualifications: %w", err)
	}

	return Me{
		Account:         toAccount(user),
		Profile:         profile,
		Qualifications:  qs,
		ProfileComplete: domain.IsCompleteForApply(profile, qs),
	}, nil
}

func (s *ProfileService) UpdateProfile(
	ctx context.Context,
	id domain.UserID,
	u domain.ProfileUpdate,
) (domain.Profile, error) {
	now := s.now().UTC()

	u, err := domain.ValidateProfileUpdate(u, now)
	if err != nil {
		return domain.Profile{}, err
	}

	p, err := s.users.UpdateProfile(ctx, id, u, now)
	if err != nil {
		return domain.Profile{}, fmt.Errorf("update profile: %w", err)
	}

	return p, nil
}

func (s *ProfileService) ListQualifications(ctx context.Context, id domain.UserID) ([]domain.Qualification, error) {
	qs, err := s.quals.List(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("list qualifications: %w", err)
	}

	return qs, nil
}

func (s *ProfileService) AddQualification(
	ctx context.Context,
	id domain.UserID,
	in QualificationInput,
) (domain.Qualification, error) {
	now := s.now().UTC()

	q, err := domain.ValidateQualification(fromInput(in), now)
	if err != nil {
		return domain.Qualification{}, err
	}

	if _, _, err := s.users.GetByID(ctx, id); err != nil {
		return domain.Qualification{}, fmt.Errorf("get user: %w", err)
	}

	q.ID = s.newID()
	q.UserID = id
	q.CreatedAt = now
	q.UpdatedAt = now

	if err := s.quals.Add(ctx, q); err != nil {
		return domain.Qualification{}, fmt.Errorf("add qualification: %w", err)
	}

	return q, nil
}

func (s *ProfileService) UpdateQualification(
	ctx context.Context,
	id domain.UserID,
	qid string,
	in QualificationInput,
) (domain.Qualification, error) {
	now := s.now().UTC()

	q, err := domain.ValidateQualification(fromInput(in), now)
	if err != nil {
		return domain.Qualification{}, err
	}

	existing, err := s.quals.List(ctx, id)
	if err != nil {
		return domain.Qualification{}, fmt.Errorf("list qualifications: %w", err)
	}

	i := slices.IndexFunc(existing, func(e domain.Qualification) bool { return e.ID == qid })
	if i < 0 {
		return domain.Qualification{}, domain.ErrQualificationNotFound
	}

	q.ID = qid
	q.UserID = id
	q.CreatedAt = existing[i].CreatedAt
	q.UpdatedAt = now

	if err := s.quals.Update(ctx, q); err != nil {
		return domain.Qualification{}, fmt.Errorf("update qualification: %w", err)
	}

	return q, nil
}

func (s *ProfileService) DeleteQualification(ctx context.Context, id domain.UserID, qid string) error {
	if err := s.quals.Delete(ctx, id, qid); err != nil {
		return fmt.Errorf("delete qualification: %w", err)
	}

	return nil
}

func fromInput(in QualificationInput) domain.Qualification {
	return domain.Qualification{
		Type:          domain.QualificationType(in.Type),
		Board:         in.Board,
		PassingYear:   in.PassingYear,
		ObtainedMarks: in.ObtainedMarks,
		TotalMarks:    in.TotalMarks,
	}
}
