package application_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/mac/fuuast_lms/internal/modules/identity/adapters/memory"
	"github.com/mac/fuuast_lms/internal/modules/identity/application"
	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
)

var testNow = time.Date(2026, 3, 4, 10, 0, 0, 0, time.UTC)

func fixedNow() time.Time { return testNow }

// seqIDs returns "id-1", "id-2", ...
func seqIDs() func() string {
	var mu sync.Mutex
	n := 0

	return func() string {
		mu.Lock()
		defer mu.Unlock()
		n++

		return fmt.Sprintf("id-%d", n)
	}
}

// fakeHasher stores "hashed:<password>" and counts Verify calls.
type fakeHasher struct {
	mu          sync.Mutex
	verifyCalls int
	verifyErr   error
	hashErr     error
}

func (h *fakeHasher) Hash(_ context.Context, pw string) (string, error) {
	if h.hashErr != nil {
		return "", h.hashErr
	}

	return "hashed:" + pw, nil
}

func (h *fakeHasher) Verify(_ context.Context, pw, hash string) (bool, error) {
	h.mu.Lock()
	h.verifyCalls++
	h.mu.Unlock()

	if h.verifyErr != nil {
		return false, h.verifyErr
	}

	return hash == "hashed:"+pw, nil
}

func (h *fakeHasher) calls() int {
	h.mu.Lock()
	defer h.mu.Unlock()

	return h.verifyCalls
}

var errBadToken = errors.New("bad token")

// fakeTokens issues "tok-<n>" tokens and verifies only those it issued.
type fakeTokens struct {
	mu     sync.Mutex
	n      int
	issued map[string]application.TokenClaims
}

func newFakeTokens() *fakeTokens {
	return &fakeTokens{issued: make(map[string]application.TokenClaims)}
}

func (f *fakeTokens) Issue(_ context.Context, id domain.UserID) (application.IssuedToken, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.n++
	value := fmt.Sprintf("tok-%d", f.n)
	exp := testNow.Add(time.Hour)
	f.issued[value] = application.TokenClaims{UserID: id, TokenID: "jti-" + value, ExpiresAt: exp}

	return application.IssuedToken{Value: value, ID: "jti-" + value, ExpiresAt: exp}, nil
}

func (f *fakeTokens) Verify(_ context.Context, raw string) (application.TokenClaims, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	c, ok := f.issued[raw]
	if !ok || !strings.HasPrefix(raw, "tok-") {
		return application.TokenClaims{}, errBadToken
	}

	return c, nil
}

// forge adds a valid-looking token for any user id.
func (f *fakeTokens) forge(raw string, id domain.UserID) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.issued[raw] = application.TokenClaims{UserID: id, TokenID: "jti-" + raw, ExpiresAt: testNow.Add(time.Hour)}
}

// statusUsers wraps the memory repository and reports chosen users as
// disabled, standing in for the not-yet-built disable use case.
type statusUsers struct {
	*memory.UserRepository
	mu       sync.Mutex
	disabled map[string]bool
}

func newStatusUsers() *statusUsers {
	return &statusUsers{UserRepository: memory.NewUserRepository(), disabled: make(map[string]bool)}
}

func (r *statusUsers) disable(email string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.disabled[email] = true
}

func (r *statusUsers) apply(u domain.User) domain.User {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.disabled[u.Email] {
		u.Status = domain.UserDisabled
	}

	return u
}

func (r *statusUsers) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	u, err := r.UserRepository.GetByEmail(ctx, email)

	return r.apply(u), err
}

func (r *statusUsers) GetByID(ctx context.Context, id domain.UserID) (domain.User, domain.Profile, error) {
	u, p, err := r.UserRepository.GetByID(ctx, id)

	return r.apply(u), p, err
}

type authEnv struct {
	svc       *application.AuthService
	users     *statusUsers
	hasher    *fakeHasher
	tokens    *fakeTokens
	blocklist *memory.TokenBlocklist
}

func newAuthEnv() authEnv {
	users := newStatusUsers()
	hasher := &fakeHasher{}
	tokens := newFakeTokens()
	blocklist := memory.NewTokenBlocklist(fixedNow)

	svc, err := application.NewAuthService(
		context.Background(), users, hasher, tokens, tokens, blocklist, fixedNow, seqIDs(),
	)
	if err != nil {
		panic(err)
	}

	return authEnv{svc: svc, users: users, hasher: hasher, tokens: tokens, blocklist: blocklist}
}
