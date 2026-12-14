package application_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/mac/fuuast_lms/internal/modules/identity/adapters/memory"
	"github.com/mac/fuuast_lms/internal/modules/identity/application"
	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
)

type profileEnv struct {
	svc   *application.ProfileService
	users *memory.UserRepository
}

// newProfileEnv returns a service with one user "u1".
func newProfileEnv(t *testing.T) profileEnv {
	t.Helper()

	users := memory.NewUserRepository()
	quals := memory.NewQualificationRepository()

	user := domain.User{ID: "u1", Email: "ali@example.com", Status: domain.UserActive, CreatedAt: testNow}
	if err := users.Create(context.Background(), user, domain.Profile{UserID: "u1", FullName: "Ali Khan"}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	return profileEnv{svc: application.NewProfileService(users, quals, fixedNow, seqIDs()), users: users}
}

func ptr[T any](v T) *T { return &v }

func matricInput() application.QualificationInput {
	return application.QualificationInput{Type: "matric", Board: "BISE Lahore", PassingYear: 2022, ObtainedMarks: 900, TotalMarks: 1100}
}

func fscInput() application.QualificationInput {
	return application.QualificationInput{Type: " FSC ", Board: "BISE Lahore", PassingYear: 2024, ObtainedMarks: 950, TotalMarks: 1100}
}

func TestGetMe(t *testing.T) {
	ctx := context.Background()
	env := newProfileEnv(t)

	me, err := env.svc.GetMe(ctx, "u1")
	if err != nil {
		t.Fatalf("GetMe: %v", err)
	}
	if me.Account.ID != "u1" || me.Account.Email != "ali@example.com" || me.Profile.FullName != "Ali Khan" {
		t.Errorf("me = %+v", me)
	}
	if me.ProfileComplete {
		t.Error("new user should not be complete")
	}
	if me.Qualifications == nil || len(me.Qualifications) != 0 {
		t.Errorf("qualifications = %#v, want empty", me.Qualifications)
	}

	if _, err := env.svc.GetMe(ctx, "nobody"); !errors.Is(err, domain.ErrUserNotFound) {
		t.Errorf("GetMe unknown = %v, want ErrUserNotFound", err)
	}
}

func TestGetMeProfileComplete(t *testing.T) {
	ctx := context.Background()
	env := newProfileEnv(t)

	dob := time.Date(2005, 1, 2, 0, 0, 0, 0, time.UTC)
	_, err := env.svc.UpdateProfile(ctx, "u1", domain.ProfileUpdate{
		CNIC:        ptr("35202-1234567-1"),
		DateOfBirth: &dob,
		Gender:      ptr("male"),
		Phone:       ptr("0300 1234567"),
		Address:     ptr("House 1, Street 2, Lahore"),
	})
	if err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}
	for _, in := range []application.QualificationInput{matricInput(), fscInput()} {
		if _, err := env.svc.AddQualification(ctx, "u1", in); err != nil {
			t.Fatalf("AddQualification: %v", err)
		}
	}

	me, err := env.svc.GetMe(ctx, "u1")
	if err != nil {
		t.Fatalf("GetMe: %v", err)
	}
	if !me.ProfileComplete {
		t.Errorf("ProfileComplete = false, me = %+v", me)
	}
}

func TestUpdateProfile(t *testing.T) {
	ctx := context.Background()
	env := newProfileEnv(t)

	p, err := env.svc.UpdateProfile(ctx, "u1", domain.ProfileUpdate{CNIC: ptr("35202-1234567-1")})
	if err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}
	if p.CNIC != "3520212345671" || p.FullName != "Ali Khan" || !p.UpdatedAt.Equal(testNow) {
		t.Errorf("profile = %+v", p)
	}
}

func TestUpdateProfileErrors(t *testing.T) {
	ctx := context.Background()
	env := newProfileEnv(t)

	if _, err := env.svc.UpdateProfile(ctx, "u1", domain.ProfileUpdate{CNIC: ptr("123")}); !errors.Is(err, domain.ErrValidation) {
		t.Errorf("bad CNIC = %v, want ErrValidation", err)
	}
	if _, err := env.svc.UpdateProfile(ctx, "u1", domain.ProfileUpdate{}); !errors.Is(err, domain.ErrValidation) {
		t.Errorf("empty update = %v, want ErrValidation", err)
	}
	if _, err := env.svc.UpdateProfile(ctx, "nobody", domain.ProfileUpdate{Phone: ptr("03001234567")}); !errors.Is(err, domain.ErrUserNotFound) {
		t.Errorf("unknown user = %v, want ErrUserNotFound", err)
	}
}

func TestAddQualification(t *testing.T) {
	ctx := context.Background()
	env := newProfileEnv(t)

	q, err := env.svc.AddQualification(ctx, "u1", fscInput())
	if err != nil {
		t.Fatalf("AddQualification: %v", err)
	}
	if q.ID != "id-1" || q.UserID != "u1" || q.Type != domain.QualFSC ||
		!q.CreatedAt.Equal(testNow) || !q.UpdatedAt.Equal(testNow) {
		t.Errorf("q = %+v", q)
	}

	list, err := env.svc.ListQualifications(ctx, "u1")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 || list[0] != q {
		t.Errorf("list = %+v", list)
	}
}

func TestAddQualificationErrors(t *testing.T) {
	ctx := context.Background()
	env := newProfileEnv(t)

	bad := application.QualificationInput{Type: "phd", Board: "", PassingYear: 1900, ObtainedMarks: 5, TotalMarks: 0}
	_, err := env.svc.AddQualification(ctx, "u1", bad)
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("err = %v, want ErrValidation", err)
	}
	if got := strings.Join(fieldNames(t, err), " "); got != "type board passingYear totalMarks" {
		t.Errorf("fields = %q", got)
	}

	if _, err := env.svc.AddQualification(ctx, "nobody", matricInput()); !errors.Is(err, domain.ErrUserNotFound) {
		t.Errorf("unknown user = %v, want ErrUserNotFound", err)
	}
}

func TestUpdateQualification(t *testing.T) {
	ctx := context.Background()
	env := newProfileEnv(t)

	added, err := env.svc.AddQualification(ctx, "u1", matricInput())
	if err != nil {
		t.Fatalf("Add: %v", err)
	}

	in := matricInput()
	in.ObtainedMarks = 1000
	got, err := env.svc.UpdateQualification(ctx, "u1", added.ID, in)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if got.ID != added.ID || got.ObtainedMarks != 1000 || !got.CreatedAt.Equal(added.CreatedAt) {
		t.Errorf("updated = %+v", got)
	}

	list, _ := env.svc.ListQualifications(ctx, "u1")
	if len(list) != 1 || list[0].ObtainedMarks != 1000 {
		t.Errorf("list = %+v", list)
	}
}

func TestUpdateQualificationErrors(t *testing.T) {
	ctx := context.Background()
	env := newProfileEnv(t)

	added, err := env.svc.AddQualification(ctx, "u1", matricInput())
	if err != nil {
		t.Fatalf("Add: %v", err)
	}

	if _, err := env.svc.UpdateQualification(ctx, "u1", "missing", matricInput()); !errors.Is(err, domain.ErrQualificationNotFound) {
		t.Errorf("missing = %v, want ErrQualificationNotFound", err)
	}
	if _, err := env.svc.UpdateQualification(ctx, "u2", added.ID, matricInput()); !errors.Is(err, domain.ErrQualificationNotFound) {
		t.Errorf("other user = %v, want ErrQualificationNotFound", err)
	}

	bad := matricInput()
	bad.ObtainedMarks = 5000
	if _, err := env.svc.UpdateQualification(ctx, "u1", added.ID, bad); !errors.Is(err, domain.ErrValidation) {
		t.Errorf("bad input = %v, want ErrValidation", err)
	}
}

func TestDeleteQualification(t *testing.T) {
	ctx := context.Background()
	env := newProfileEnv(t)

	added, err := env.svc.AddQualification(ctx, "u1", matricInput())
	if err != nil {
		t.Fatalf("Add: %v", err)
	}

	if err := env.svc.DeleteQualification(ctx, "u2", added.ID); !errors.Is(err, domain.ErrQualificationNotFound) {
		t.Errorf("other user delete = %v, want ErrQualificationNotFound", err)
	}
	if err := env.svc.DeleteQualification(ctx, "u1", added.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := env.svc.DeleteQualification(ctx, "u1", added.ID); !errors.Is(err, domain.ErrQualificationNotFound) {
		t.Errorf("second delete = %v, want ErrQualificationNotFound", err)
	}

	list, _ := env.svc.ListQualifications(ctx, "u1")
	if len(list) != 0 {
		t.Errorf("list = %+v, want empty", list)
	}
}

func TestProfileServiceCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	env := newProfileEnv(t)

	checks := map[string]error{}
	_, checks["GetMe"] = env.svc.GetMe(ctx, "u1")
	_, checks["UpdateProfile"] = env.svc.UpdateProfile(ctx, "u1", domain.ProfileUpdate{Phone: ptr("03001234567")})
	_, checks["List"] = env.svc.ListQualifications(ctx, "u1")
	_, checks["Add"] = env.svc.AddQualification(ctx, "u1", matricInput())
	_, checks["Update"] = env.svc.UpdateQualification(ctx, "u1", "q", matricInput())
	checks["Delete"] = env.svc.DeleteQualification(ctx, "u1", "q")

	for name, err := range checks {
		if !errors.Is(err, context.Canceled) {
			t.Errorf("%s = %v, want context.Canceled", name, fmt.Sprint(err))
		}
	}
}
