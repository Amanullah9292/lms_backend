package mock_test

import (
	"context"
	"strings"
	"testing"

	"github.com/mac/fuuast_lms/internal/modules/identity/adapters/mock"
)

func TestHasherRoundTrip(t *testing.T) {
	ctx := context.Background()
	h := mock.NewPasswordHasher()

	hash, err := h.Hash(ctx, "student_pass")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if !strings.HasPrefix(hash, "mock-sha256$") {
		t.Fatalf("hash %q lacks mock prefix", hash)
	}
	if strings.Contains(hash, "student_pass") {
		t.Fatalf("hash contains the plain password: %q", hash)
	}

	tests := []struct {
		password string
		want     bool
	}{
		{"student_pass", true},
		{"student_pasS", false},
		{"", false},
	}
	for _, tt := range tests {
		ok, err := h.Verify(ctx, tt.password, hash)
		if err != nil {
			t.Fatalf("Verify(%q): %v", tt.password, err)
		}
		if ok != tt.want {
			t.Fatalf("Verify(%q) = %v, want %v", tt.password, ok, tt.want)
		}
	}
}

func TestHasherRejectsForeignHash(t *testing.T) {
	ok, err := mock.NewPasswordHasher().Verify(context.Background(), "x", "$2a$12$notmock")
	if err != nil || ok {
		t.Fatalf("Verify = (%v, %v), want (false, nil)", ok, err)
	}
}

func TestHasherHonoursContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	h := mock.NewPasswordHasher()
	if _, err := h.Hash(ctx, "pw"); err == nil {
		t.Fatal("Hash: want context error")
	}
	if _, err := h.Verify(ctx, "pw", "h"); err == nil {
		t.Fatal("Verify: want context error")
	}
}
