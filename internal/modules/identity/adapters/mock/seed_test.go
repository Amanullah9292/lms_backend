package mock_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mac/fuuast_lms/internal/modules/identity/adapters/memory"
	"github.com/mac/fuuast_lms/internal/modules/identity/adapters/mock"
	"github.com/mac/fuuast_lms/internal/modules/identity/adapters/token"
	"github.com/mac/fuuast_lms/internal/modules/identity/application"
	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
	"github.com/mac/fuuast_lms/internal/platform/authctx"
	"github.com/mac/fuuast_lms/internal/platform/security"
)

// newAuth wires a real AuthService with the mock hasher and in-memory
// adapters, as mock mode will at startup.
func newAuth(t *testing.T) application.AuthUseCases {
	t.Helper()

	jwtSvc, err := security.NewJWTService([]byte("test-secret-that-is-at-least-32-bytes!"), time.Hour, nil)
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}
	tokens := token.NewJWT(jwtSvc)

	svc, err := application.NewAuthService(
		context.Background(),
		memory.NewUserRepository(),
		mock.NewPasswordHasher(),
		tokens, tokens,
		memory.NewTokenBlocklist(nil),
		nil, nil,
	)
	if err != nil {
		t.Fatalf("NewAuthService: %v", err)
	}

	return svc
}

func TestSeedAccountsCanLogIn(t *testing.T) {
	ctx := context.Background()
	auth := newAuth(t)
	types := mock.NewUserTypes()

	if err := mock.Seed(ctx, auth, types); err != nil {
		t.Fatalf("Seed: %v", err)
	}

	want := map[string]authctx.UserType{
		"super@lms.local":       authctx.TypeSuperAdmin,
		"campusadmin@lms.local": authctx.TypeCampusAdmin,
		"user@lms.local":        authctx.TypeUser,
		"student@lms.local":     authctx.TypeStudent,
	}

	accounts := mock.Accounts()
	if len(accounts) != len(want) {
		t.Fatalf("got %d accounts, want %d", len(accounts), len(want))
	}

	for _, a := range accounts {
		sess, err := auth.Login(ctx, a.Email, a.Password)
		if err != nil {
			t.Fatalf("Login(%s): %v", a.Email, err)
		}
		if got := types.TypeOf(ctx, sess.UserID); got != want[a.Email] {
			t.Fatalf("%s type = %q, want %q", a.Email, got, want[a.Email])
		}

		if _, err := auth.Login(ctx, a.Email, "wrong-password"); !errors.Is(err, domain.ErrInvalidCredentials) {
			t.Fatalf("Login(%s, wrong) err = %v, want ErrInvalidCredentials", a.Email, err)
		}
	}
}

func TestSeedTwiceFails(t *testing.T) {
	ctx := context.Background()
	auth := newAuth(t)
	types := mock.NewUserTypes()

	if err := mock.Seed(ctx, auth, types); err != nil {
		t.Fatalf("first Seed: %v", err)
	}
	if err := mock.Seed(ctx, auth, types); !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("second Seed err = %v, want ErrEmailTaken", err)
	}
}

func TestAccountsReturnsCopy(t *testing.T) {
	a := mock.Accounts()
	a[0].Password = "changed"

	if mock.Accounts()[0].Password == "changed" {
		t.Fatal("Accounts shares its slice with callers")
	}
}
