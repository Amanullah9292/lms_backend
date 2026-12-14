package mock_test

import (
	"bytes"
	"context"
	"log"
	"strings"
	"testing"

	"github.com/mac/fuuast_lms/internal/modules/identity/adapters/mock"
	"github.com/mac/fuuast_lms/internal/modules/identity/application"
)

func newLoggingAuth(t *testing.T) (*mock.LoggingAuth, *bytes.Buffer) {
	t.Helper()

	ctx := context.Background()
	inner := newAuth(t)
	types := mock.NewUserTypes()
	if err := mock.Seed(ctx, inner, types); err != nil {
		t.Fatalf("Seed: %v", err)
	}

	var buf bytes.Buffer
	return mock.NewLoggingAuth(inner, types, log.New(&buf, "", 0)), &buf
}

func TestLoggingAuthSeededAccount(t *testing.T) {
	auth, buf := newLoggingAuth(t)

	sess, err := auth.Login(context.Background(), "  Super@LMS.local ", "super_pass")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}

	got := buf.String()
	if want := "[MOCK] login ok: super@lms.local (super_admin)\n"; got != want {
		t.Fatalf("log = %q, want %q", got, want)
	}
	if strings.Contains(got, "super_pass") || strings.Contains(got, sess.Token) {
		t.Fatalf("log leaks password or token: %q", got)
	}
}

func TestLoggingAuthSignedUpUserLogsIDNotEmail(t *testing.T) {
	ctx := context.Background()
	auth, buf := newLoggingAuth(t)

	const email, password = "real.person@example.com", "real-secret-1"
	acc, err := auth.SignUp(ctx, application.SignUpInput{Email: email, Password: password, FullName: "Real Person"})
	if err != nil {
		t.Fatalf("SignUp: %v", err)
	}

	sess, err := auth.Login(ctx, email, password)
	if err != nil {
		t.Fatalf("Login: %v", err)
	}

	got := buf.String()
	if want := "[MOCK] login ok: user " + string(acc.ID) + " (user)\n"; got != want {
		t.Fatalf("log = %q, want %q", got, want)
	}
	for _, secret := range []string{email, password, sess.Token} {
		if strings.Contains(got, secret) {
			t.Fatalf("log leaks %q: %q", secret, got)
		}
	}
}

func TestLoggingAuthFailedLoginLogsNothing(t *testing.T) {
	auth, buf := newLoggingAuth(t)

	if _, err := auth.Login(context.Background(), "super@lms.local", "wrong"); err == nil {
		t.Fatal("Login: want error")
	}
	if buf.Len() != 0 {
		t.Fatalf("failed login was logged: %q", buf.String())
	}
}

func TestLoggingAuthDelegates(t *testing.T) {
	ctx := context.Background()
	auth, _ := newLoggingAuth(t)

	sess, err := auth.Login(ctx, "student@lms.local", "student_pass")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}

	id, err := auth.Authenticate(ctx, sess.Token)
	if err != nil || id != sess.UserID {
		t.Fatalf("Authenticate = (%q, %v), want (%q, nil)", id, err, sess.UserID)
	}

	if err := auth.Logout(ctx, sess.Token); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if _, err := auth.Authenticate(ctx, sess.Token); err == nil {
		t.Fatal("Authenticate after Logout: want error")
	}
}
