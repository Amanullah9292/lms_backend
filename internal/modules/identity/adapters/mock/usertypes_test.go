package mock_test

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/mac/fuuast_lms/internal/modules/identity/adapters/mock"
	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
	"github.com/mac/fuuast_lms/internal/platform/authctx"
)

func TestUserTypes(t *testing.T) {
	ctx := context.Background()
	types := mock.NewUserTypes()

	if got := types.TypeOf(ctx, "unknown"); got != authctx.TypeUser {
		t.Fatalf("default = %q, want user", got)
	}

	types.Set("u-1", authctx.TypeStudent)
	if got := types.TypeOf(ctx, "u-1"); got != authctx.TypeStudent {
		t.Fatalf("got %q, want student", got)
	}

	types.Set("u-1", authctx.TypeSuperAdmin)
	if got := types.CampusOf(ctx, "u-1"); got != "" {
		t.Fatalf("campus without SetCampus = %q, want empty", got)
	}
	types.SetCampus("u-1", "PBK001")
	if got := types.CampusOf(ctx, "u-1"); got != "PBK001" {
		t.Fatalf("campus = %q, want PBK001", got)
	}
	if got := types.TypeOf(ctx, "u-1"); got != authctx.TypeSuperAdmin {
		t.Fatalf("after replace got %q, want admin", got)
	}
}

func TestUserTypesConcurrent(t *testing.T) {
	ctx := context.Background()
	types := mock.NewUserTypes()

	var wg sync.WaitGroup
	for i := range 50 {
		wg.Add(2)
		id := domain.UserID(fmt.Sprintf("u-%d", i))
		go func() { defer wg.Done(); types.Set(id, authctx.TypeStudent) }()
		go func() { defer wg.Done(); _ = types.TypeOf(ctx, id) }()
	}
	wg.Wait()

	for i := range 50 {
		id := domain.UserID(fmt.Sprintf("u-%d", i))
		if got := types.TypeOf(ctx, id); got != authctx.TypeStudent {
			t.Fatalf("%s = %q, want student", id, got)
		}
	}
}
