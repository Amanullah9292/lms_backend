package authctx_test

import (
	"context"
	"testing"

	"github.com/mac/fuuast_lms/internal/platform/authctx"
)

func TestRoundTrip(t *testing.T) {
	want := authctx.Principal{UserID: "u-1", Type: authctx.TypeStudent}

	ctx := authctx.WithPrincipal(context.Background(), want)

	got, ok := authctx.PrincipalFrom(ctx)
	if !ok {
		t.Fatal("PrincipalFrom: ok = false, want true")
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestMissing(t *testing.T) {
	got, ok := authctx.PrincipalFrom(context.Background())
	if ok {
		t.Fatalf("ok = true for empty context, got %+v", got)
	}
	if got != (authctx.Principal{}) {
		t.Fatalf("got %+v, want zero value", got)
	}
}

// otherKey mimics another package storing a Principal-shaped value
// under its own key; it must not be read as the caller.
type otherKey struct{}

func TestOtherKeyIgnored(t *testing.T) {
	ctx := context.WithValue(context.Background(), otherKey{},
		authctx.Principal{UserID: "intruder", Type: authctx.TypeSuperAdmin})

	if got, ok := authctx.PrincipalFrom(ctx); ok {
		t.Fatalf("value under foreign key was read: %+v", got)
	}
}

func TestInnerValueWins(t *testing.T) {
	outer := authctx.WithPrincipal(context.Background(),
		authctx.Principal{UserID: "u-1", Type: authctx.TypeUser})
	inner := authctx.WithPrincipal(outer,
		authctx.Principal{UserID: "u-2", Type: authctx.TypeSuperAdmin})

	if got, _ := authctx.PrincipalFrom(inner); got.UserID != "u-2" {
		t.Fatalf("inner UserID = %q, want u-2", got.UserID)
	}
	if got, _ := authctx.PrincipalFrom(outer); got.UserID != "u-1" {
		t.Fatalf("outer changed: UserID = %q, want u-1", got.UserID)
	}
}

func TestToken(t *testing.T) {
	if _, ok := authctx.TokenFrom(context.Background()); ok {
		t.Fatal("TokenFrom on empty ctx: ok = true, want false")
	}

	if _, ok := authctx.TokenFrom(authctx.WithToken(context.Background(), "")); ok {
		t.Fatal("TokenFrom with empty token: ok = true, want false")
	}

	got, ok := authctx.TokenFrom(authctx.WithToken(context.Background(), "raw-tok"))
	if !ok || got != "raw-tok" {
		t.Fatalf("TokenFrom = %q, %v; want raw-tok, true", got, ok)
	}
}
