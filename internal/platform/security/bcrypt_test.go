package security

import (
	"context"
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

// Tests use the minimum cost to stay fast; cost does not change behaviour.
func newTestHasher(t *testing.T) *BcryptHasher {
	t.Helper()

	h, err := NewBcryptHasher(bcrypt.MinCost)
	if err != nil {
		t.Fatalf("NewBcryptHasher: %v", err)
	}

	return h
}

func TestNewBcryptHasher_Cost(t *testing.T) {
	tests := []struct {
		name    string
		cost    int
		wantErr bool
	}{
		{"default", DefaultBcryptCost, false},
		{"min", bcrypt.MinCost, false},
		{"max", bcrypt.MaxCost, false},
		{"below min", bcrypt.MinCost - 1, true},
		{"above max", bcrypt.MaxCost + 1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewBcryptHasher(tt.cost)
			if tt.wantErr != (err != nil) {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && !errors.Is(err, ErrInvalidCost) {
				t.Fatalf("err = %v, want ErrInvalidCost", err)
			}
		})
	}
}

func TestBcryptHasher_HashAndVerify(t *testing.T) {
	h := newTestHasher(t)
	ctx := context.Background()

	hash, err := h.Hash(ctx, "correct-horse")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}

	if hash == "" || hash == "correct-horse" {
		t.Fatalf("Hash returned unusable value %q", hash)
	}

	ok, err := h.Verify(ctx, "correct-horse", hash)
	if err != nil || !ok {
		t.Fatalf("Verify(correct) = %v, %v; want true, nil", ok, err)
	}

	ok, err = h.Verify(ctx, "wrong-password", hash)
	if err != nil || ok {
		t.Fatalf("Verify(wrong) = %v, %v; want false, nil", ok, err)
	}
}

func TestBcryptHasher_HashIsSalted(t *testing.T) {
	h := newTestHasher(t)
	ctx := context.Background()

	a, err := h.Hash(ctx, "same-password")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}

	b, err := h.Hash(ctx, "same-password")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}

	if a == b {
		t.Fatal("two hashes of the same password are equal; want different salts")
	}
}

func TestBcryptHasher_PasswordLength(t *testing.T) {
	h := newTestHasher(t)
	ctx := context.Background()

	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{"empty", "", true},
		{"7 bytes", strings.Repeat("a", 7), true},
		{"8 bytes", strings.Repeat("a", 8), false},
		{"72 bytes", strings.Repeat("a", 72), false},
		{"73 bytes", strings.Repeat("a", 73), true},
		// 4 runes but 8 bytes (é = 2 bytes): limit is in bytes.
		{"multibyte 8 bytes", "éééé", false},
		// 3 runes but 6 bytes: too short even though it "looks" ok.
		{"multibyte 6 bytes", "ééé", true},
		// 25 three-byte runes = 75 bytes > 72.
		{"multibyte 75 bytes", strings.Repeat("€", 25), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := h.Hash(ctx, tt.password)
			if tt.wantErr != (err != nil) {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && !errors.Is(err, ErrPasswordLength) {
				t.Fatalf("err = %v, want ErrPasswordLength", err)
			}
		})
	}
}

func TestBcryptHasher_VerifyOutOfRangeIsFalse(t *testing.T) {
	h := newTestHasher(t)
	ctx := context.Background()

	hash, err := h.Hash(ctx, strings.Repeat("a", 72))
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}

	// 73 bytes shares the first 72 with the stored password; bcrypt
	// alone would accept it. We must not.
	ok, err := h.Verify(ctx, strings.Repeat("a", 73), hash)
	if err != nil || ok {
		t.Fatalf("Verify(73 bytes) = %v, %v; want false, nil", ok, err)
	}
}

func TestBcryptHasher_VerifyMalformedHash(t *testing.T) {
	h := newTestHasher(t)

	ok, err := h.Verify(context.Background(), "correct-horse", "not-a-bcrypt-hash")
	if err == nil || ok {
		t.Fatalf("Verify(malformed) = %v, %v; want false, error", ok, err)
	}
}

func TestBcryptHasher_CancelledContext(t *testing.T) {
	h := newTestHasher(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := h.Hash(ctx, "correct-horse"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Hash err = %v, want context.Canceled", err)
	}

	if _, err := h.Verify(ctx, "correct-horse", "x"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Verify err = %v, want context.Canceled", err)
	}
}
