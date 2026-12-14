package httpx_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mac/fuuast_lms/internal/platform/authctx"
	"github.com/mac/fuuast_lms/internal/platform/httpx"
)

// fakeAuth knows three tokens; "boom" fails internally.
type fakeAuth struct{}

func (fakeAuth) Authenticate(_ context.Context, raw string) (authctx.Principal, error) {
	switch raw {
	case "admin-tok":
		return authctx.Principal{UserID: "a1", Type: authctx.TypeSuperAdmin}, nil
	case "user-tok":
		return authctx.Principal{UserID: "u1", Type: authctx.TypeUser}, nil
	case "student-tok":
		return authctx.Principal{UserID: "s1", Type: authctx.TypeStudent}, nil
	case "boom":
		return authctx.Principal{}, errors.New("store down")
	default:
		return authctx.Principal{}, fmt.Errorf("verify: %w", httpx.ErrUnauthenticated)
	}
}

// echoPrincipal writes 200 and the caller's ID, or 299 if none.
var echoPrincipal = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	p, ok := authctx.PrincipalFrom(r.Context())
	if !ok {
		w.WriteHeader(299)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(p.UserID))
})

func serve(h http.Handler, method, target, authorization string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestAuthenticate(t *testing.T) {
	h := httpx.Authenticate(fakeAuth{})(echoPrincipal)

	tests := []struct {
		name       string
		header     string
		wantStatus int
		wantCode   string
		wantBody   string
	}{
		{name: "ok", header: "Bearer user-tok", wantStatus: 200, wantBody: "u1"},
		{name: "scheme case-insensitive", header: "bearer user-tok", wantStatus: 200, wantBody: "u1"},
		{name: "missing header", header: "", wantStatus: 401, wantCode: httpx.CodeUnauthenticated},
		{name: "wrong scheme", header: "Basic dXNlcjpwYXNz", wantStatus: 401, wantCode: httpx.CodeUnauthenticated},
		{name: "empty token", header: "Bearer   ", wantStatus: 401, wantCode: httpx.CodeUnauthenticated},
		{name: "no space", header: "Beareruser-tok", wantStatus: 401, wantCode: httpx.CodeUnauthenticated},
		{name: "rejected token", header: "Bearer nope", wantStatus: 401, wantCode: httpx.CodeUnauthenticated},
		{name: "internal failure", header: "Bearer boom", wantStatus: 500, wantCode: httpx.CodeInternalError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(h, http.MethodGet, "/x", tt.header)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantCode == "" {
				if rec.Body.String() != tt.wantBody {
					t.Fatalf("body = %q, want %q", rec.Body.String(), tt.wantBody)
				}
				return
			}
			if body := decodeBody(t, rec); body.Code != tt.wantCode {
				t.Fatalf("code = %q, want %q", body.Code, tt.wantCode)
			}
			if tt.wantStatus == 401 && rec.Header().Get("WWW-Authenticate") != "Bearer" {
				t.Fatal("401 without WWW-Authenticate: Bearer")
			}
		})
	}
}

func TestRequireType(t *testing.T) {
	tests := []struct {
		name       string
		mw         func(http.Handler) http.Handler
		header     string
		wantStatus int
	}{
		{"admin ok", httpx.RequireSuperAdmin, "Bearer admin-tok", 200},
		{"student blocked from admin", httpx.RequireSuperAdmin, "Bearer student-tok", 403},
		{"student ok", httpx.RequireStudent, "Bearer student-tok", 200},
		{"admin is not student (no hierarchy)", httpx.RequireStudent, "Bearer admin-tok", 403},
		{"user ok", httpx.RequireUser, "Bearer user-tok", 200},
		{"list allows either", httpx.RequireType(authctx.TypeStudent, authctx.TypeSuperAdmin), "Bearer admin-tok", 200},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := httpx.Authenticate(fakeAuth{})(tt.mw(echoPrincipal))
			rec := serve(h, http.MethodGet, "/x", tt.header)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantStatus == 403 {
				if body := decodeBody(t, rec); body.Code != httpx.CodeForbidden {
					t.Fatalf("code = %q, want FORBIDDEN", body.Code)
				}
			}
		})
	}
}

func TestRequireTypeWithoutAuthenticate(t *testing.T) {
	rec := serve(httpx.RequireSuperAdmin(echoPrincipal), http.MethodGet, "/x", "Bearer admin-tok")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 when no principal is stored", rec.Code)
	}
}

func TestAuthenticateStoresToken(t *testing.T) {
	h := httpx.Authenticate(fakeAuth{})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, ok := authctx.TokenFrom(r.Context())
		if !ok {
			w.WriteHeader(299)
			return
		}
		_, _ = w.Write([]byte(raw))
	}))

	rec := serve(h, http.MethodGet, "/x", "Bearer user-tok")
	if rec.Code != http.StatusOK || rec.Body.String() != "user-tok" {
		t.Fatalf("got %d %q, want 200 user-tok", rec.Code, rec.Body.String())
	}
}
