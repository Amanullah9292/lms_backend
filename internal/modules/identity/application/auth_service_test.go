package application_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/mac/fuuast_lms/internal/modules/identity/application"
	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
)

func validSignUp() application.SignUpInput {
	return application.SignUpInput{Email: "  Ali@Example.com ", Password: "secret123", FullName: " Ali Khan "}
}

func fieldNames(t *testing.T, err error) []string {
	t.Helper()

	var ve *domain.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("err = %v, want *domain.ValidationError", err)
	}

	names := make([]string, len(ve.Fields))
	for i, f := range ve.Fields {
		names[i] = f.Field
	}

	return names
}

func TestNewAuthServiceHashError(t *testing.T) {
	boom := errors.New("boom")
	_, err := application.NewAuthService(
		context.Background(), nil, &fakeHasher{hashErr: boom}, nil, nil, nil, nil, nil,
	)
	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want boom", err)
	}
}

func TestSignUp(t *testing.T) {
	ctx := context.Background()
	env := newAuthEnv()

	acc, err := env.svc.SignUp(ctx, validSignUp())
	if err != nil {
		t.Fatalf("SignUp: %v", err)
	}

	if acc.ID != "id-1" || acc.Email != "ali@example.com" ||
		acc.Status != domain.UserActive || !acc.CreatedAt.Equal(testNow) {
		t.Errorf("account = %+v", acc)
	}

	user, profile, err := env.users.GetByID(ctx, acc.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if user.PasswordHash != "hashed:secret123" {
		t.Errorf("stored hash = %q", user.PasswordHash)
	}
	if profile.FullName != "Ali Khan" || profile.UserID != acc.ID {
		t.Errorf("profile = %+v", profile)
	}
}

func TestSignUpEmailTaken(t *testing.T) {
	ctx := context.Background()
	env := newAuthEnv()

	if _, err := env.svc.SignUp(ctx, validSignUp()); err != nil {
		t.Fatalf("SignUp: %v", err)
	}

	in := validSignUp()
	in.Email = "ALI@example.com"
	if _, err := env.svc.SignUp(ctx, in); !errors.Is(err, domain.ErrEmailTaken) {
		t.Errorf("second SignUp = %v, want ErrEmailTaken", err)
	}
}

func TestSignUpValidation(t *testing.T) {
	tests := []struct {
		name string
		in   application.SignUpInput
		want string
	}{
		{"all bad", application.SignUpInput{Email: "nope", Password: "short", FullName: "A"}, "email fullName password"},
		{"password short", application.SignUpInput{Email: "a@b.co", Password: "1234567", FullName: "Ali"}, "password"},
		{"password 73 bytes", application.SignUpInput{Email: "a@b.co", Password: strings.Repeat("x", 73), FullName: "Ali"}, "password"},
		{"email only", application.SignUpInput{Email: "", Password: "12345678", FullName: "Ali"}, "email"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newAuthEnv()

			_, err := env.svc.SignUp(context.Background(), tt.in)
			if !errors.Is(err, domain.ErrValidation) {
				t.Fatalf("err = %v, want ErrValidation", err)
			}
			if got := strings.Join(fieldNames(t, err), " "); got != tt.want {
				t.Errorf("fields = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSignUpPassword72BytesOK(t *testing.T) {
	env := newAuthEnv()
	in := validSignUp()
	in.Password = strings.Repeat("x", 72)

	if _, err := env.svc.SignUp(context.Background(), in); err != nil {
		t.Errorf("SignUp: %v", err)
	}
}

func TestLogin(t *testing.T) {
	ctx := context.Background()
	env := newAuthEnv()
	acc, err := env.svc.SignUp(ctx, validSignUp())
	if err != nil {
		t.Fatalf("SignUp: %v", err)
	}

	sess, err := env.svc.Login(ctx, " ALI@example.com", "secret123")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if sess.Token == "" || sess.UserID != acc.ID || !sess.ExpiresAt.After(testNow) {
		t.Errorf("session = %+v", sess)
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	ctx := context.Background()
	env := newAuthEnv()
	if _, err := env.svc.SignUp(ctx, validSignUp()); err != nil {
		t.Fatalf("SignUp: %v", err)
	}

	tests := []struct {
		name, email, password string
	}{
		{"wrong password", "ali@example.com", "wrongpass"},
		{"unknown email", "nobody@example.com", "secret123"},
		{"malformed email", "not-an-email", "secret123"},
		{"empty", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := env.hasher.calls()

			_, err := env.svc.Login(ctx, tt.email, tt.password)
			if !errors.Is(err, domain.ErrInvalidCredentials) {
				t.Errorf("err = %v, want ErrInvalidCredentials", err)
			}

			// A hash check always runs, so timing does not reveal the email.
			if env.hasher.calls() != before+1 {
				t.Errorf("Verify calls = %d, want %d", env.hasher.calls(), before+1)
			}
		})
	}
}

func TestLoginDisabledUser(t *testing.T) {
	ctx := context.Background()
	env := newAuthEnv()
	in := validSignUp()
	if _, err := env.svc.SignUp(ctx, in); err != nil {
		t.Fatalf("SignUp: %v", err)
	}
	disableUser(t, env, "ali@example.com")

	if _, err := env.svc.Login(ctx, "ali@example.com", in.Password); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Errorf("err = %v, want ErrInvalidCredentials", err)
	}
}

func TestLoginHasherError(t *testing.T) {
	ctx := context.Background()
	env := newAuthEnv()
	if _, err := env.svc.SignUp(ctx, validSignUp()); err != nil {
		t.Fatalf("SignUp: %v", err)
	}

	boom := errors.New("boom")
	env.hasher.verifyErr = boom

	_, err := env.svc.Login(ctx, "ali@example.com", "secret123")
	if !errors.Is(err, boom) || errors.Is(err, domain.ErrInvalidCredentials) {
		t.Errorf("err = %v, want wrapped boom", err)
	}
}

func TestAuthenticate(t *testing.T) {
	ctx := context.Background()
	env := newAuthEnv()
	acc, sess := signUpAndLogin(t, env)

	id, err := env.svc.Authenticate(ctx, sess.Token)
	if err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	if id != acc.ID {
		t.Errorf("id = %q, want %q", id, acc.ID)
	}
}

func TestAuthenticateRejects(t *testing.T) {
	ctx := context.Background()

	t.Run("empty token", func(t *testing.T) {
		env := newAuthEnv()
		if _, err := env.svc.Authenticate(ctx, ""); !errors.Is(err, application.ErrUnauthenticated) {
			t.Errorf("err = %v", err)
		}
	})

	t.Run("bad token", func(t *testing.T) {
		env := newAuthEnv()
		if _, err := env.svc.Authenticate(ctx, "garbage"); !errors.Is(err, application.ErrUnauthenticated) {
			t.Errorf("err = %v", err)
		}
	})

	t.Run("blocked token", func(t *testing.T) {
		env := newAuthEnv()
		_, sess := signUpAndLogin(t, env)
		if err := env.svc.Logout(ctx, sess.Token); err != nil {
			t.Fatalf("Logout: %v", err)
		}
		if _, err := env.svc.Authenticate(ctx, sess.Token); !errors.Is(err, application.ErrUnauthenticated) {
			t.Errorf("err = %v", err)
		}
	})

	t.Run("unknown user", func(t *testing.T) {
		env := newAuthEnv()
		env.tokens.forge("tok-ghost", "ghost")
		if _, err := env.svc.Authenticate(ctx, "tok-ghost"); !errors.Is(err, application.ErrUnauthenticated) {
			t.Errorf("err = %v", err)
		}
	})

	t.Run("disabled user", func(t *testing.T) {
		env := newAuthEnv()
		_, sess := signUpAndLogin(t, env)
		disableUser(t, env, "ali@example.com")
		if _, err := env.svc.Authenticate(ctx, sess.Token); !errors.Is(err, application.ErrUnauthenticated) {
			t.Errorf("err = %v", err)
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		env := newAuthEnv()
		_, sess := signUpAndLogin(t, env)
		cctx, cancel := context.WithCancel(ctx)
		cancel()
		_, err := env.svc.Authenticate(cctx, sess.Token)
		if !errors.Is(err, context.Canceled) || errors.Is(err, application.ErrUnauthenticated) {
			t.Errorf("err = %v, want context.Canceled only", err)
		}
	})
}

func TestLogout(t *testing.T) {
	ctx := context.Background()
	env := newAuthEnv()
	_, sess := signUpAndLogin(t, env)

	if err := env.svc.Logout(ctx, sess.Token); err != nil {
		t.Fatalf("Logout: %v", err)
	}

	blocked, err := env.blocklist.IsBlocked(ctx, "jti-"+sess.Token)
	if err != nil || !blocked {
		t.Errorf("IsBlocked = %v, %v; want true", blocked, err)
	}

	// Second logout with the same token is rejected.
	if err := env.svc.Logout(ctx, sess.Token); !errors.Is(err, application.ErrUnauthenticated) {
		t.Errorf("second Logout = %v, want ErrUnauthenticated", err)
	}

	// Other sessions keep working.
	other, err := env.svc.Login(ctx, "ali@example.com", "secret123")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if _, err := env.svc.Authenticate(ctx, other.Token); err != nil {
		t.Errorf("other session: %v", err)
	}
}

func TestLogoutBadToken(t *testing.T) {
	env := newAuthEnv()
	if err := env.svc.Logout(context.Background(), "garbage"); !errors.Is(err, application.ErrUnauthenticated) {
		t.Errorf("err = %v, want ErrUnauthenticated", err)
	}
}

func signUpAndLogin(t *testing.T, env authEnv) (application.Account, application.Session) {
	t.Helper()
	ctx := context.Background()

	acc, err := env.svc.SignUp(ctx, validSignUp())
	if err != nil {
		t.Fatalf("SignUp: %v", err)
	}

	sess, err := env.svc.Login(ctx, "ali@example.com", "secret123")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}

	return acc, sess
}

// disableUser marks the user disabled in the test repository wrapper.
// There is no disable use case yet (M2).
func disableUser(t *testing.T, env authEnv, email string) {
	t.Helper()
	env.users.disable(email)
}
