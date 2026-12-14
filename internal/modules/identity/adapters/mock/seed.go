package mock

import (
	"context"
	"fmt"

	"github.com/mac/fuuast_lms/internal/modules/identity/application"
	"github.com/mac/fuuast_lms/internal/platform/authctx"
)

// Account is one seeded mock login. The passwords are fixed and public
// on purpose: they exist only in mock mode (MOCK_AUTH=true).
type Account struct {
	Email    string
	Password string
	FullName string
	Type     authctx.UserType

	// CampusCode is set only for the campus admin.
	CampusCode string
}

// Accounts returns the seeded mock logins, one per user type. It returns
// a new slice each call, so callers cannot change the seed list.
func Accounts() []Account {
	return []Account{
		{Email: "super@lms.local", Password: "super_pass", FullName: "Mock Super Admin", Type: authctx.TypeSuperAdmin},
		{Email: "campusadmin@lms.local", Password: "campusadmin_pass", FullName: "Mock Campus Admin", Type: authctx.TypeCampusAdmin, CampusCode: "PBK001"},
		{Email: "user@lms.local", Password: "user_pass", FullName: "Mock User", Type: authctx.TypeUser},
		{Email: "student@lms.local", Password: "student_pass", FullName: "Mock Student", Type: authctx.TypeStudent},
	}
}

// Seed creates every mock account through the normal SignUp use case and
// records its type. It fails if an account already exists.
func Seed(ctx context.Context, auth application.AuthUseCases, types *UserTypes) error {
	for _, a := range Accounts() {
		acc, err := auth.SignUp(ctx, application.SignUpInput{
			Email:    a.Email,
			Password: a.Password,
			FullName: a.FullName,
		})
		if err != nil {
			return fmt.Errorf("seed %s: %w", a.Email, err)
		}

		types.Set(acc.ID, a.Type)

		if a.CampusCode != "" {
			types.SetCampus(acc.ID, a.CampusCode)
		}
	}

	return nil
}

// isSeededEmail reports whether email (already normalized) belongs to a
// mock account. Only these fake emails may appear in logs.
func isSeededEmail(email string) bool {
	for _, a := range Accounts() {
		if a.Email == email {
			return true
		}
	}

	return false
}
