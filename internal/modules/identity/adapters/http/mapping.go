package httpadapter

import (
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	openapi "github.com/mac/fuuast_lms/internal/modules/identity/adapters/http/generated"
	"github.com/mac/fuuast_lms/internal/modules/identity/application"
	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
	"github.com/mac/fuuast_lms/internal/platform/httpx"
)

// Request → application.

func toProfileUpdate(r openapi.ProfileUpdateRequest) domain.ProfileUpdate {
	u := domain.ProfileUpdate{
		FullName:   r.FullName,
		FatherName: r.FatherName,
		CNIC:       r.Cnic,
		Phone:      r.Phone,
		Address:    r.Address,
	}

	if r.DateOfBirth != nil {
		dob := r.DateOfBirth.Time
		u.DateOfBirth = &dob
	}

	if r.Gender != nil {
		g := string(*r.Gender)
		u.Gender = &g
	}

	return u
}

func toQualificationInput(r openapi.QualificationRequest) application.QualificationInput {
	return application.QualificationInput{
		Type:          string(r.Type),
		Board:         r.Board,
		PassingYear:   r.PassingYear,
		ObtainedMarks: r.ObtainedMarks,
		TotalMarks:    r.TotalMarks,
	}
}

// Application → response. None of these carry the password hash.

func toAccount(a application.Account) openapi.Account {
	return openapi.Account{
		Id:        string(a.ID),
		Email:     a.Email,
		Status:    openapi.AccountStatus(a.Status),
		CreatedAt: a.CreatedAt,
	}
}

func toProfile(p domain.Profile) openapi.Profile {
	return openapi.Profile{
		FullName:    p.FullName,
		FatherName:  p.FatherName,
		Cnic:        p.CNIC,
		DateOfBirth: toDate(p.DateOfBirth),
		Gender:      p.Gender,
		Phone:       p.Phone,
		Address:     p.Address,
		UpdatedAt:   p.UpdatedAt,
	}
}

func toQualification(q domain.Qualification) openapi.Qualification {
	return openapi.Qualification{
		Id:            q.ID,
		Type:          openapi.QualificationType(q.Type),
		Level:         openapi.QualificationLevel(q.Type.Level()),
		Board:         q.Board,
		PassingYear:   q.PassingYear,
		ObtainedMarks: q.ObtainedMarks,
		TotalMarks:    q.TotalMarks,
		Percentage:    q.Percentage(),
		CreatedAt:     q.CreatedAt,
		UpdatedAt:     q.UpdatedAt,
	}
}

// toQualifications never returns nil, so JSON shows [] and not null.
func toQualifications(list []domain.Qualification) []openapi.Qualification {
	out := make([]openapi.Qualification, 0, len(list))
	for _, q := range list {
		out = append(out, toQualification(q))
	}

	return out
}

func toMe(m application.Me) openapi.MeResponse {
	return openapi.MeResponse{
		Account:         toAccount(m.Account),
		Profile:         toProfile(m.Profile),
		Qualifications:  toQualifications(m.Qualifications),
		ProfileComplete: m.ProfileComplete,
	}
}

func toDate(t *time.Time) *openapi_types.Date {
	if t == nil {
		return nil
	}

	return &openapi_types.Date{Time: *t}
}

func toFieldErrors(list []domain.FieldError) []httpx.FieldError {
	out := make([]httpx.FieldError, 0, len(list))
	for _, f := range list {
		out = append(out, httpx.FieldError{Field: f.Field, Reason: f.Reason})
	}

	return out
}
