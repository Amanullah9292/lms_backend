package security

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var testSecret = []byte("0123456789abcdef0123456789abcdef") // 32 bytes

// fakeClock is a settable clock for deterministic tests.
type fakeClock struct{ t time.Time }

func (c *fakeClock) Now() time.Time { return c.t }

func newTestJWT(t *testing.T, clock *fakeClock) *JWTService {
	t.Helper()

	s, err := NewJWTService(testSecret, time.Hour, clock.Now)
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}

	return s
}

func startClock() *fakeClock {
	return &fakeClock{t: time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)}
}

func TestNewJWTService_Validation(t *testing.T) {
	tests := []struct {
		name    string
		secret  []byte
		ttl     time.Duration
		wantErr error
	}{
		{"ok", testSecret, time.Hour, nil},
		{"short secret", testSecret[:31], time.Hour, ErrSecretTooShort},
		{"nil secret", nil, time.Hour, ErrSecretTooShort},
		{"zero ttl", testSecret, 0, ErrInvalidTTL},
		{"negative ttl", testSecret, -time.Second, ErrInvalidTTL},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewJWTService(tt.secret, tt.ttl, nil)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestNewJWTService_CopiesSecret(t *testing.T) {
	secret := append([]byte(nil), testSecret...)
	clock := startClock()

	s, err := NewJWTService(secret, time.Hour, clock.Now)
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}

	tok, err := s.Issue(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	secret[0] ^= 0xFF // caller mutates its slice

	if _, err := s.Verify(context.Background(), tok.Value); err != nil {
		t.Fatalf("Verify after caller mutation: %v", err)
	}
}

func TestJWTService_IssueAndVerify(t *testing.T) {
	clock := startClock()
	s := newTestJWT(t, clock)
	ctx := context.Background()

	tok, err := s.Issue(ctx, "user-1")
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	if want := clock.t.Add(time.Hour); !tok.ExpiresAt.Equal(want) {
		t.Fatalf("ExpiresAt = %v, want %v", tok.ExpiresAt, want)
	}

	if tok.ID == "" {
		t.Fatal("Token.ID is empty")
	}

	clock.t = clock.t.Add(30 * time.Minute)

	claims, err := s.Verify(ctx, tok.Value)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}

	if claims.Subject != "user-1" {
		t.Errorf("Subject = %q, want user-1", claims.Subject)
	}

	if claims.ID != tok.ID {
		t.Errorf("ID = %q, want %q", claims.ID, tok.ID)
	}

	if !claims.ExpiresAt.Equal(tok.ExpiresAt) {
		t.Errorf("ExpiresAt = %v, want %v", claims.ExpiresAt, tok.ExpiresAt)
	}

	if !claims.IssuedAt.Equal(startClock().t) {
		t.Errorf("IssuedAt = %v, want %v", claims.IssuedAt, startClock().t)
	}
}

func TestJWTService_UniqueIDs(t *testing.T) {
	s := newTestJWT(t, startClock())
	ctx := context.Background()

	a, err := s.Issue(ctx, "user-1")
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	b, err := s.Issue(ctx, "user-1")
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	if a.ID == b.ID {
		t.Fatal("two tokens share a jti")
	}
}

func TestJWTService_IssueEmptySubject(t *testing.T) {
	s := newTestJWT(t, startClock())

	if _, err := s.Issue(context.Background(), ""); !errors.Is(err, ErrEmptySubject) {
		t.Fatalf("err = %v, want ErrEmptySubject", err)
	}
}

func TestJWTService_Expired(t *testing.T) {
	clock := startClock()
	s := newTestJWT(t, clock)
	ctx := context.Background()

	tok, err := s.Issue(ctx, "user-1")
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	clock.t = clock.t.Add(time.Hour + time.Second)

	if _, err := s.Verify(ctx, tok.Value); !errors.Is(err, ErrTokenExpired) {
		t.Fatalf("err = %v, want ErrTokenExpired", err)
	}
}

// signRaw signs arbitrary claims, for building hostile tokens.
func signRaw(t *testing.T, method jwt.SigningMethod, key any, claims jwt.Claims) string {
	t.Helper()

	s, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	return s
}

func TestJWTService_RejectsBadTokens(t *testing.T) {
	clock := startClock()
	s := newTestJWT(t, clock)
	ctx := context.Background()

	now := clock.t
	valid := jwt.RegisteredClaims{
		Subject:   "user-1",
		ID:        "jti-1",
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
	}

	good, err := s.Issue(ctx, "user-1")
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	parts := strings.Split(good.Value, ".")
	tampered := parts[0] + "." + parts[1] + "x" + "." + parts[2]

	noSub := valid
	noSub.Subject = ""

	noJTI := valid
	noJTI.ID = ""

	noExp := valid
	noExp.ExpiresAt = nil

	noIat := valid
	noIat.IssuedAt = nil

	futureIat := valid
	futureIat.IssuedAt = jwt.NewNumericDate(now.Add(time.Hour))

	tests := []struct {
		name string
		raw  string
	}{
		{"empty", ""},
		{"garbage", "not.a.jwt"},
		{"tampered payload", tampered},
		{"wrong secret", signRaw(t, jwt.SigningMethodHS256,
			[]byte("ffffffffffffffffffffffffffffffff"), valid)},
		{"alg none", signRaw(t, jwt.SigningMethodNone,
			jwt.UnsafeAllowNoneSignatureType, valid)},
		{"alg HS512", signRaw(t, jwt.SigningMethodHS512, testSecret, valid)},
		{"missing sub", signRaw(t, jwt.SigningMethodHS256, testSecret, noSub)},
		{"missing jti", signRaw(t, jwt.SigningMethodHS256, testSecret, noJTI)},
		{"missing exp", signRaw(t, jwt.SigningMethodHS256, testSecret, noExp)},
		{"missing iat", signRaw(t, jwt.SigningMethodHS256, testSecret, noIat)},
		{"iat in future", signRaw(t, jwt.SigningMethodHS256, testSecret, futureIat)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := s.Verify(ctx, tt.raw)
			if !errors.Is(err, ErrInvalidToken) {
				t.Fatalf("err = %v, want ErrInvalidToken", err)
			}
		})
	}
}

func TestJWTService_CancelledContext(t *testing.T) {
	s := newTestJWT(t, startClock())

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := s.Issue(ctx, "user-1"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Issue err = %v, want context.Canceled", err)
	}

	if _, err := s.Verify(ctx, "x"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Verify err = %v, want context.Canceled", err)
	}
}
