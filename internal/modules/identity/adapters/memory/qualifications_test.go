package memory

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
)

func newQual(id, userID string, typ domain.QualificationType) domain.Qualification {
	return domain.Qualification{
		ID:            id,
		UserID:        domain.UserID(userID),
		Type:          typ,
		Board:         "BISE Lahore",
		PassingYear:   2022,
		ObtainedMarks: 900,
		TotalMarks:    1100,
		CreatedAt:     testTime,
		UpdatedAt:     testTime,
	}
}

func ids(qs []domain.Qualification) []string {
	out := make([]string, len(qs))
	for i, q := range qs {
		out[i] = q.ID
	}

	return out
}

func TestQualificationRepositoryAddAndListOrder(t *testing.T) {
	ctx := context.Background()
	r := NewQualificationRepository()

	for _, q := range []domain.Qualification{
		newQual("q1", "u1", domain.QualMatric),
		newQual("q2", "u2", domain.QualMatric),
		newQual("q3", "u1", domain.QualFSC),
	} {
		if err := r.Add(ctx, q); err != nil {
			t.Fatalf("Add %s: %v", q.ID, err)
		}
	}

	got, err := r.List(ctx, "u1")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if fmt.Sprint(ids(got)) != "[q1 q3]" {
		t.Errorf("List u1 = %v, want [q1 q3]", ids(got))
	}

	empty, err := r.List(ctx, "nobody")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if empty == nil || len(empty) != 0 {
		t.Errorf("List unknown user = %#v, want empty non-nil slice", empty)
	}
}

func TestQualificationRepositoryUpdate(t *testing.T) {
	ctx := context.Background()
	r := NewQualificationRepository()
	if err := r.Add(ctx, newQual("q1", "u1", domain.QualMatric)); err != nil {
		t.Fatalf("Add: %v", err)
	}

	changed := newQual("q1", "u1", domain.QualMatric)
	changed.ObtainedMarks = 1000
	if err := r.Update(ctx, changed); err != nil {
		t.Fatalf("Update: %v", err)
	}

	got, _ := r.List(ctx, "u1")
	if len(got) != 1 || got[0].ObtainedMarks != 1000 {
		t.Errorf("after Update = %+v", got)
	}
}

func TestQualificationRepositoryOwnerCheck(t *testing.T) {
	ctx := context.Background()
	r := NewQualificationRepository()
	if err := r.Add(ctx, newQual("q1", "u1", domain.QualMatric)); err != nil {
		t.Fatalf("Add: %v", err)
	}

	// Another user tries to change or delete u1's qualification.
	if err := r.Update(ctx, newQual("q1", "u2", domain.QualFSC)); !errors.Is(err, domain.ErrQualificationNotFound) {
		t.Errorf("Update other user's = %v, want ErrQualificationNotFound", err)
	}
	if err := r.Delete(ctx, "u2", "q1"); !errors.Is(err, domain.ErrQualificationNotFound) {
		t.Errorf("Delete other user's = %v, want ErrQualificationNotFound", err)
	}

	got, _ := r.List(ctx, "u1")
	if len(got) != 1 || got[0].Type != domain.QualMatric {
		t.Errorf("u1 data changed: %+v", got)
	}
	if other, _ := r.List(ctx, "u2"); len(other) != 0 {
		t.Errorf("u2 got data: %+v", other)
	}
}

func TestQualificationRepositoryNotFound(t *testing.T) {
	ctx := context.Background()
	r := NewQualificationRepository()

	if err := r.Update(ctx, newQual("missing", "u1", domain.QualFSC)); !errors.Is(err, domain.ErrQualificationNotFound) {
		t.Errorf("Update = %v, want ErrQualificationNotFound", err)
	}
	if err := r.Delete(ctx, "u1", "missing"); !errors.Is(err, domain.ErrQualificationNotFound) {
		t.Errorf("Delete = %v, want ErrQualificationNotFound", err)
	}
}

func TestQualificationRepositoryDelete(t *testing.T) {
	ctx := context.Background()
	r := NewQualificationRepository()
	for _, id := range []string{"q1", "q2", "q3"} {
		if err := r.Add(ctx, newQual(id, "u1", domain.QualFSC)); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}

	if err := r.Delete(ctx, "u1", "q2"); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	got, _ := r.List(ctx, "u1")
	if fmt.Sprint(ids(got)) != "[q1 q3]" {
		t.Errorf("after Delete = %v, want [q1 q3]", ids(got))
	}
}

func TestQualificationRepositoryListReturnsCopy(t *testing.T) {
	ctx := context.Background()
	r := NewQualificationRepository()
	if err := r.Add(ctx, newQual("q1", "u1", domain.QualMatric)); err != nil {
		t.Fatalf("Add: %v", err)
	}

	got, _ := r.List(ctx, "u1")
	got[0].ObtainedMarks = 1
	_ = append(got[:0], newQual("x", "u1", domain.QualFA))

	again, _ := r.List(ctx, "u1")
	if again[0].ID != "q1" || again[0].ObtainedMarks != 900 {
		t.Errorf("stored data changed via List result: %+v", again)
	}
}

func TestQualificationRepositoryCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := NewQualificationRepository()
	q := newQual("q1", "u1", domain.QualMatric)

	if _, err := r.List(ctx, "u1"); !errors.Is(err, context.Canceled) {
		t.Errorf("List = %v, want context.Canceled", err)
	}
	if err := r.Add(ctx, q); !errors.Is(err, context.Canceled) {
		t.Errorf("Add = %v, want context.Canceled", err)
	}
	if err := r.Update(ctx, q); !errors.Is(err, context.Canceled) {
		t.Errorf("Update = %v, want context.Canceled", err)
	}
	if err := r.Delete(ctx, "u1", "q1"); !errors.Is(err, context.Canceled) {
		t.Errorf("Delete = %v, want context.Canceled", err)
	}
}

func TestQualificationRepositoryConcurrent(t *testing.T) {
	ctx := context.Background()
	r := NewQualificationRepository()

	const n = 50
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := r.Add(ctx, newQual(fmt.Sprintf("q%d", i), "u1", domain.QualFSC)); err != nil {
				t.Errorf("Add: %v", err)
			}
			if _, err := r.List(ctx, "u1"); err != nil {
				t.Errorf("List: %v", err)
			}
		}()
	}
	wg.Wait()

	got, _ := r.List(ctx, "u1")
	if len(got) != n {
		t.Errorf("len = %d, want %d", len(got), n)
	}
}
