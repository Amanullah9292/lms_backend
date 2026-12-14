package memory

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
)

var testTime = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func newUser(id, email string) (domain.User, domain.Profile) {
	u := domain.User{
		ID:           domain.UserID(id),
		Email:        email,
		PasswordHash: "hash",
		Status:       domain.UserActive,
		CreatedAt:    testTime,
		UpdatedAt:    testTime,
	}
	p := domain.Profile{UserID: u.ID, FullName: "Ali Khan", UpdatedAt: testTime}

	return u, p
}

func ptr[T any](v T) *T { return &v }

func TestUserRepositoryCreateAndGet(t *testing.T) {
	ctx := context.Background()
	r := NewUserRepository()
	u, p := newUser("u1", "ali@example.com")

	if err := r.Create(ctx, u, p); err != nil {
		t.Fatalf("Create: %v", err)
	}

	gotUser, err := r.GetByEmail(ctx, "ali@example.com")
	if err != nil {
		t.Fatalf("GetByEmail: %v", err)
	}
	if gotUser != u {
		t.Errorf("GetByEmail = %+v, want %+v", gotUser, u)
	}

	gotUser, gotProfile, err := r.GetByID(ctx, "u1")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if gotUser != u {
		t.Errorf("GetByID user = %+v, want %+v", gotUser, u)
	}
	if gotProfile.FullName != "Ali Khan" || gotProfile.UserID != "u1" {
		t.Errorf("GetByID profile = %+v", gotProfile)
	}
}

func TestUserRepositoryEmailTaken(t *testing.T) {
	ctx := context.Background()
	r := NewUserRepository()

	u1, p1 := newUser("u1", "ali@example.com")
	if err := r.Create(ctx, u1, p1); err != nil {
		t.Fatalf("Create: %v", err)
	}

	u2, p2 := newUser("u2", "ali@example.com")
	if err := r.Create(ctx, u2, p2); !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("Create duplicate = %v, want ErrEmailTaken", err)
	}

	if _, _, err := r.GetByID(ctx, "u2"); !errors.Is(err, domain.ErrUserNotFound) {
		t.Errorf("failed Create stored user: GetByID = %v", err)
	}
}

func TestUserRepositoryNotFound(t *testing.T) {
	ctx := context.Background()
	r := NewUserRepository()

	if _, err := r.GetByEmail(ctx, "none@example.com"); !errors.Is(err, domain.ErrUserNotFound) {
		t.Errorf("GetByEmail = %v, want ErrUserNotFound", err)
	}
	if _, _, err := r.GetByID(ctx, "none"); !errors.Is(err, domain.ErrUserNotFound) {
		t.Errorf("GetByID = %v, want ErrUserNotFound", err)
	}
	if _, err := r.UpdateProfile(ctx, "none", domain.ProfileUpdate{}, testTime); !errors.Is(err, domain.ErrUserNotFound) {
		t.Errorf("UpdateProfile = %v, want ErrUserNotFound", err)
	}
}

func TestUserRepositoryUpdateProfile(t *testing.T) {
	ctx := context.Background()
	r := NewUserRepository()
	u, p := newUser("u1", "ali@example.com")
	if err := r.Create(ctx, u, p); err != nil {
		t.Fatalf("Create: %v", err)
	}

	later := testTime.Add(time.Hour)
	dob := time.Date(2005, 6, 7, 0, 0, 0, 0, time.UTC)
	got, err := r.UpdateProfile(ctx, "u1", domain.ProfileUpdate{
		CNIC:        ptr("3520212345671"),
		DateOfBirth: &dob,
	}, later)
	if err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}

	if got.CNIC != "3520212345671" || got.FullName != "Ali Khan" ||
		got.DateOfBirth == nil || !got.DateOfBirth.Equal(dob) || !got.UpdatedAt.Equal(later) {
		t.Errorf("UpdateProfile = %+v", got)
	}

	_, stored, err := r.GetByID(ctx, "u1")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if stored.CNIC != "3520212345671" {
		t.Errorf("stored CNIC = %q", stored.CNIC)
	}
}

func TestUserRepositoryReturnsCopies(t *testing.T) {
	ctx := context.Background()
	r := NewUserRepository()
	dob := time.Date(2005, 6, 7, 0, 0, 0, 0, time.UTC)
	u, p := newUser("u1", "ali@example.com")
	p.DateOfBirth = &dob

	if err := r.Create(ctx, u, p); err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Changing the caller's value after Create must not change the store.
	*p.DateOfBirth = dob.AddDate(1, 0, 0)

	_, got, err := r.GetByID(ctx, "u1")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if !got.DateOfBirth.Equal(time.Date(2005, 6, 7, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("stored DOB changed via Create input: %v", got.DateOfBirth)
	}

	// Changing a returned value must not change the store.
	*got.DateOfBirth = dob.AddDate(2, 0, 0)

	_, again, _ := r.GetByID(ctx, "u1")
	if !again.DateOfBirth.Equal(time.Date(2005, 6, 7, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("stored DOB changed via GetByID result: %v", again.DateOfBirth)
	}

	// Same for UpdateProfile's result.
	updated, err := r.UpdateProfile(ctx, "u1", domain.ProfileUpdate{Phone: ptr("03001234567")}, testTime)
	if err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}
	*updated.DateOfBirth = dob.AddDate(3, 0, 0)

	_, again, _ = r.GetByID(ctx, "u1")
	if !again.DateOfBirth.Equal(time.Date(2005, 6, 7, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("stored DOB changed via UpdateProfile result: %v", again.DateOfBirth)
	}
}

func TestUserRepositoryCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := NewUserRepository()
	u, p := newUser("u1", "ali@example.com")

	if err := r.Create(ctx, u, p); !errors.Is(err, context.Canceled) {
		t.Errorf("Create = %v, want context.Canceled", err)
	}
	if _, err := r.GetByEmail(ctx, u.Email); !errors.Is(err, context.Canceled) {
		t.Errorf("GetByEmail = %v, want context.Canceled", err)
	}
	if _, _, err := r.GetByID(ctx, u.ID); !errors.Is(err, context.Canceled) {
		t.Errorf("GetByID = %v, want context.Canceled", err)
	}
	if _, err := r.UpdateProfile(ctx, u.ID, domain.ProfileUpdate{}, testTime); !errors.Is(err, context.Canceled) {
		t.Errorf("UpdateProfile = %v, want context.Canceled", err)
	}
}

func TestUserRepositoryConcurrentCreateSameEmail(t *testing.T) {
	ctx := context.Background()
	r := NewUserRepository()

	const n = 50
	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		success int
	)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			u, p := newUser(fmt.Sprintf("u%d", i), "same@example.com")
			err := r.Create(ctx, u, p)
			if err == nil {
				mu.Lock()
				success++
				mu.Unlock()
			} else if !errors.Is(err, domain.ErrEmailTaken) {
				t.Errorf("Create: %v", err)
			}
			_, _ = r.GetByEmail(ctx, "same@example.com")
		}()
	}
	wg.Wait()

	if success != 1 {
		t.Errorf("successful creates = %d, want 1", success)
	}
}
