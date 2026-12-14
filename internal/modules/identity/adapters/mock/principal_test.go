package mock_test

import (
	"context"
	"errors"
	"testing"

	"github.com/mac/fuuast_lms/internal/modules/identity/adapters/mock"
	"github.com/mac/fuuast_lms/internal/platform/authctx"
	"github.com/mac/fuuast_lms/internal/platform/httpx"
)

func TestPrincipalResolver(t *testing.T) {
	ctx := context.Background()
	auth := newAuth(t)
	types := mock.NewUserTypes()
	if err := mock.Seed(ctx, auth, types); err != nil {
		t.Fatalf("Seed: %v", err)
	}

	resolver := mock.NewPrincipalResolver(auth, types)

	for _, a := range mock.Accounts() {
		sess, err := auth.Login(ctx, a.Email, a.Password)
		if err != nil {
			t.Fatalf("Login(%s): %v", a.Email, err)
		}

		p, err := resolver.Authenticate(ctx, sess.Token)
		if err != nil {
			t.Fatalf("Authenticate(%s): %v", a.Email, err)
		}
		want := authctx.Principal{UserID: string(sess.UserID), Type: a.Type, CampusCode: a.CampusCode}
		if p != want {
			t.Fatalf("got %+v, want %+v", p, want)
		}
	}
}

func TestPrincipalResolverRejects(t *testing.T) {
	ctx := context.Background()
	auth := newAuth(t)
	types := mock.NewUserTypes()
	if err := mock.Seed(ctx, auth, types); err != nil {
		t.Fatalf("Seed: %v", err)
	}
	resolver := mock.NewPrincipalResolver(auth, types)

	sess, err := auth.Login(ctx, "user@lms.local", "user_pass")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if err := auth.Logout(ctx, sess.Token); err != nil {
		t.Fatalf("Logout: %v", err)
	}

	for name, tok := range map[string]string{"garbage": "not-a-jwt", "logged out": sess.Token} {
		if _, err := resolver.Authenticate(ctx, tok); !errors.Is(err, httpx.ErrUnauthenticated) {
			t.Fatalf("%s: err = %v, want httpx.ErrUnauthenticated", name, err)
		}
	}
}

func TestPrincipalResolverPassesOtherErrors(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := mock.NewPrincipalResolver(newAuth(t), mock.NewUserTypes()).Authenticate(ctx, "x")
	if err == nil || errors.Is(err, httpx.ErrUnauthenticated) {
		t.Fatalf("err = %v, want a non-auth error for a cancelled context", err)
	}
}
