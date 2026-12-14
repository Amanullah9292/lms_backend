package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-chi/chi/v5"

	"github.com/mac/fuuast_lms/internal/platform/httpx"
)

const guardSpec = `
openapi: 3.1.0
info: {title: test, version: "1"}
security: [{bearerAuth: []}]
paths:
  /public:
    get:
      security: []
      responses: {"204": {description: ok}}
  /me:
    get:
      responses: {"204": {description: ok}}
  /admin:
    post:
      security: [{bearerAuth: [super_admin]}]
      responses: {"204": {description: ok}}
  /items/{itemId}:
    put:
      security: [{bearerAuth: [student, super_admin]}]
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [name]
              properties: {name: {type: string}}
      responses: {"204": {description: ok}}
components:
  securitySchemes:
    bearerAuth: {type: http, scheme: bearer}
`

func loadSpec(t *testing.T, src string) *openapi3.T {
	t.Helper()

	spec, err := openapi3.NewLoader().LoadFromData([]byte(src))
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	return spec
}

// guardRouter mounts the spec routes plus one route missing from it.
func guardRouter(t *testing.T) http.Handler {
	t.Helper()

	guard, err := httpx.Guard(loadSpec(t, guardSpec), fakeAuth{})
	if err != nil {
		t.Fatalf("Guard: %v", err)
	}

	r := chi.NewRouter()
	r.With(guard).Get("/public", echoPrincipal)
	r.With(guard).Get("/me", echoPrincipal)
	r.With(guard).Post("/admin", echoPrincipal)
	r.With(guard).Put("/items/{itemId}", echoPrincipal)
	r.With(guard).Get("/not-in-spec", echoPrincipal)
	return r
}

func TestGuard(t *testing.T) {
	h := guardRouter(t)

	tests := []struct {
		name       string
		method     string
		target     string
		header     string
		wantStatus int
	}{
		{"public without token", "GET", "/public", "", 299},
		{"inherited: no token", "GET", "/me", "", 401},
		{"inherited: any user", "GET", "/me", "Bearer user-tok", 200},
		{"admin route: admin", "POST", "/admin", "Bearer admin-tok", 200},
		{"admin route: student", "POST", "/admin", "Bearer student-tok", 403},
		{"admin route: no token", "POST", "/admin", "", 401},
		{"either: student", "PUT", "/items/1", "Bearer student-tok", 200},
		{"either: admin", "PUT", "/items/1", "Bearer admin-tok", 200},
		{"either: user", "PUT", "/items/1", "Bearer user-tok", 403},
		{"route not in spec denied", "GET", "/not-in-spec", "Bearer admin-tok", 403},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(h, tt.method, tt.target, tt.header)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}

// The generated code applies its middleware list in reverse, so modules
// pass [validator, guard]; with chi.With the guard is simply listed first.
func TestGuardRunsBeforeValidator(t *testing.T) {
	spec := loadSpec(t, guardSpec)

	guard, err := httpx.Guard(spec, fakeAuth{})
	if err != nil {
		t.Fatalf("Guard: %v", err)
	}
	validate, err := httpx.RequestValidator(loadSpec(t, guardSpec))
	if err != nil {
		t.Fatalf("RequestValidator: %v", err)
	}

	r := chi.NewRouter()
	r.With(guard, validate).Put("/items/{itemId}", echoPrincipal)

	req := func(auth string) *http.Request {
		q, _ := http.NewRequest(http.MethodPut, "/items/1", strings.NewReader(`{"bad":1}`))
		q.Header.Set("Content-Type", "application/json")
		if auth != "" {
			q.Header.Set("Authorization", auth)
		}
		return q
	}

	rec := serveReq(r, req(""))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("no token: status = %d, want 401 before any field errors (body %s)", rec.Code, rec.Body.String())
	}

	rec = serveReq(r, req("Bearer student-tok"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("with token: status = %d, want 400 from validator", rec.Code)
	}
}

func TestGuardRejectsBadSpecs(t *testing.T) {
	base := `
openapi: 3.1.0
info: {title: test, version: "1"}
paths:
  /x:
    get:
      security: %s
      responses: {"204": {description: ok}}
components:
  securitySchemes:
    bearerAuth: {type: http, scheme: bearer}
    apiKey: {type: apiKey, in: header, name: X-Key}
`
	tests := []struct {
		name     string
		security string
		wantErr  string
	}{
		{"unknown role", "[{bearerAuth: [teacher]}]", `unknown role "teacher"`},
		{"non-bearer scheme", "[{apiKey: []}]", `not an http bearer scheme`},
		{"optional auth", "[{}, {bearerAuth: []}]", "optional auth"},
		{"combined schemes", "[{bearerAuth: [], apiKey: []}]", "combining several schemes"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := loadSpec(t, strings.Replace(base, "%s", tt.security, 1))

			_, err := httpx.Guard(spec, fakeAuth{})
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("err = %v, want containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestGuardNilArgs(t *testing.T) {
	if _, err := httpx.Guard(nil, fakeAuth{}); err == nil {
		t.Fatal("nil spec: want error")
	}
	if _, err := httpx.Guard(loadSpec(t, guardSpec), nil); err == nil {
		t.Fatal("nil authenticator: want error")
	}
}

func serveReq(h http.Handler, r *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}
