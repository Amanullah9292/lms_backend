package httpadapter_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	httpadapter "github.com/mac/fuuast_lms/internal/modules/identity/adapters/http"
	openapi "github.com/mac/fuuast_lms/internal/modules/identity/adapters/http/generated"
	"github.com/mac/fuuast_lms/internal/modules/identity/adapters/memory"
	"github.com/mac/fuuast_lms/internal/modules/identity/adapters/mock"
	"github.com/mac/fuuast_lms/internal/modules/identity/adapters/token"
	"github.com/mac/fuuast_lms/internal/modules/identity/application"
	"github.com/mac/fuuast_lms/internal/platform/httpx"
	"github.com/mac/fuuast_lms/internal/platform/security"
)

// newServer builds the real mock identity stack behind the full chain:
// guard → body limit → validator → strict handler. The seeded accounts
// exist.
func newServer(t *testing.T) http.Handler {
	t.Helper()
	ctx := context.Background()

	jwtService, err := security.NewJWTService([]byte(strings.Repeat("k", 32)), time.Hour, nil)
	if err != nil {
		t.Fatalf("jwt: %v", err)
	}
	jwt := token.NewJWT(jwtService)

	users := memory.NewUserRepository()
	auth, err := application.NewAuthService(
		ctx, users, mock.NewPasswordHasher(), jwt, jwt,
		memory.NewTokenBlocklist(nil), nil, nil,
	)
	if err != nil {
		t.Fatalf("auth service: %v", err)
	}
	profile := application.NewProfileService(users, memory.NewQualificationRepository(), nil, nil)

	types := mock.NewUserTypes()
	if err := mock.Seed(ctx, auth, types); err != nil {
		t.Fatalf("seed: %v", err)
	}

	validatorSpec, err := openapi.GetSwagger()
	if err != nil {
		t.Fatalf("spec: %v", err)
	}
	guardSpec, err := openapi.GetSwagger()
	if err != nil {
		t.Fatalf("spec: %v", err)
	}

	validator, err := httpx.RequestValidator(validatorSpec)
	if err != nil {
		t.Fatalf("validator: %v", err)
	}
	guard, err := httpx.Guard(guardSpec, mock.NewPrincipalResolver(auth, types))
	if err != nil {
		t.Fatalf("guard: %v", err)
	}

	return openapi.HandlerWithOptions(
		openapi.NewStrictHandlerWithOptions(
			httpadapter.NewHandler(auth, profile),
			nil,
			openapi.StrictHTTPServerOptions{
				RequestErrorHandlerFunc:  httpx.RequestErrorHandler,
				ResponseErrorHandlerFunc: httpx.ResponseErrorHandler,
			},
		),
		openapi.ChiServerOptions{
			BaseRouter:       chi.NewRouter(),
			Middlewares:      []openapi.MiddlewareFunc{validator, httpx.LimitJSONBody, guard},
			ErrorHandlerFunc: httpx.ParamErrorHandler,
		},
	)
}

func do(t *testing.T, h http.Handler, method, path, tok, body string) *httptest.ResponseRecorder {
	t.Helper()

	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, path, nil)
	} else {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	}
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func expect(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()

	if rec.Code != status {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, status, rec.Body.String())
	}

	if code == "" {
		return
	}

	var e struct{ Code string }
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("decode error body: %v", err)
	}
	if e.Code != code {
		t.Fatalf("code = %q, want %q", e.Code, code)
	}
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()

	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode: %v; body %s", err, rec.Body.String())
	}
	return v
}

func login(t *testing.T, h http.Handler, email, password string) string {
	t.Helper()

	rec := do(t, h, http.MethodPost, "/api/v1/auth/login", "",
		`{"email":"`+email+`","password":"`+password+`"}`)
	expect(t, rec, http.StatusOK, "")

	tok := decode[openapi.LoginResponse](t, rec).AccessToken
	if tok == "" {
		t.Fatal("empty access token")
	}
	return tok
}

func TestSignUp(t *testing.T) {
	h := newServer(t)

	rec := do(t, h, http.MethodPost, "/api/v1/auth/signup", "",
		`{"email":"New@Example.com","password":"secret_pass","fullName":"New Person"}`)
	expect(t, rec, http.StatusCreated, "")

	if strings.Contains(strings.ToLower(rec.Body.String()), "password") {
		t.Fatalf("response leaks password: %s", rec.Body.String())
	}

	acc := decode[openapi.Account](t, rec)
	if acc.Email != "new@example.com" || acc.Status != "active" || acc.Id == "" {
		t.Fatalf("account = %+v", acc)
	}

	// The new account can log in.
	login(t, h, "new@example.com", "secret_pass")

	tests := []struct {
		name   string
		body   string
		status int
		code   string
	}{
		{"email taken", `{"email":"new@example.com","password":"secret_pass","fullName":"Again"}`, 409, "EMAIL_TAKEN"},
		{"short password", `{"email":"x@example.com","password":"short","fullName":"X Person"}`, 400, httpx.CodeValidationFailed},
		{"missing field", `{"email":"x@example.com","password":"secret_pass"}`, 400, httpx.CodeValidationFailed},
		{"unknown field", `{"email":"x@example.com","password":"secret_pass","fullName":"X","role":"super_admin"}`, 400, httpx.CodeValidationFailed},
		{"malformed", `{"email":`, 400, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, h, http.MethodPost, "/api/v1/auth/signup", "", tt.body)
			expect(t, rec, tt.status, tt.code)
		})
	}

	// Service validation errors list the bad fields.
	rec = do(t, h, http.MethodPost, "/api/v1/auth/signup", "",
		`{"email":"x@example.com","password":"short","fullName":"X Person"}`)
	body := decode[openapi.ErrorResponse](t, rec)
	if body.Fields == nil || len(*body.Fields) == 0 || (*body.Fields)[0].Field != "password" {
		t.Fatalf("fields = %+v", body.Fields)
	}
}

func TestLogin(t *testing.T) {
	h := newServer(t)

	// Every user type logs in.
	for _, a := range mock.Accounts() {
		login(t, h, a.Email, a.Password)
	}

	rec := do(t, h, http.MethodPost, "/api/v1/auth/login", "",
		`{"email":"user@lms.local","password":"wrong_pass"}`)
	expect(t, rec, http.StatusUnauthorized, "INVALID_CREDENTIALS")

	rec = do(t, h, http.MethodPost, "/api/v1/auth/login", "",
		`{"email":"nobody@lms.local","password":"wrong_pass"}`)
	expect(t, rec, http.StatusUnauthorized, "INVALID_CREDENTIALS")
}

func TestLogout(t *testing.T) {
	h := newServer(t)
	tok := login(t, h, "user@lms.local", "user_pass")

	expect(t, do(t, h, http.MethodPost, "/api/v1/auth/logout", "", ""), 401, httpx.CodeUnauthenticated)
	expect(t, do(t, h, http.MethodPost, "/api/v1/auth/logout", tok, ""), 204, "")

	// The token is blocked now.
	expect(t, do(t, h, http.MethodGet, "/api/v1/me", tok, ""), 401, httpx.CodeUnauthenticated)
	expect(t, do(t, h, http.MethodPost, "/api/v1/auth/logout", tok, ""), 401, httpx.CodeUnauthenticated)
}

func TestMe(t *testing.T) {
	h := newServer(t)

	expect(t, do(t, h, http.MethodGet, "/api/v1/me", "", ""), 401, httpx.CodeUnauthenticated)
	expect(t, do(t, h, http.MethodGet, "/api/v1/me", "bad", ""), 401, httpx.CodeUnauthenticated)

	// Every user type may read its own data.
	for _, a := range mock.Accounts() {
		rec := do(t, h, http.MethodGet, "/api/v1/me", login(t, h, a.Email, a.Password), "")
		expect(t, rec, http.StatusOK, "")

		me := decode[openapi.MeResponse](t, rec)
		if me.Account.Email != a.Email || me.Profile.FullName != a.FullName {
			t.Fatalf("me = %+v", me)
		}
		if me.Qualifications == nil {
			t.Fatal("qualifications is null, want []")
		}
	}
}

func TestUpdateProfile(t *testing.T) {
	h := newServer(t)
	tok := login(t, h, "student@lms.local", "student_pass")

	rec := do(t, h, http.MethodPatch, "/api/v1/me/profile", tok,
		`{"fatherName":"Father Name","cnic":"35202-1234567-1","dateOfBirth":"2004-05-06","gender":"male"}`)
	expect(t, rec, http.StatusOK, "")

	p := decode[openapi.Profile](t, rec)
	if p.Cnic != "3520212345671" || p.Gender != "male" || p.FullName != "Mock Student" ||
		p.DateOfBirth == nil || p.DateOfBirth.String() != "2004-05-06" {
		t.Fatalf("profile = %+v", p)
	}

	// "" clears an optional field.
	rec = do(t, h, http.MethodPatch, "/api/v1/me/profile", tok, `{"gender":""}`)
	expect(t, rec, http.StatusOK, "")
	if p := decode[openapi.Profile](t, rec); p.Gender != "" || p.Cnic != "3520212345671" {
		t.Fatalf("profile = %+v", p)
	}

	expect(t, do(t, h, http.MethodPatch, "/api/v1/me/profile", tok, `{"cnic":"123"}`), 400, httpx.CodeValidationFailed)
	expect(t, do(t, h, http.MethodPatch, "/api/v1/me/profile", tok, `{"gender":"x"}`), 400, httpx.CodeValidationFailed)
	expect(t, do(t, h, http.MethodPatch, "/api/v1/me/profile", "", `{"gender":""}`), 401, httpx.CodeUnauthenticated)
}

func TestQualifications(t *testing.T) {
	h := newServer(t)
	tok := login(t, h, "user@lms.local", "user_pass")
	other := login(t, h, "student@lms.local", "student_pass")

	const base = "/api/v1/me/qualifications"

	rec := do(t, h, http.MethodPost, base, tok,
		`{"type":"matric","board":"BISE Lahore","passingYear":2020,"obtainedMarks":990,"totalMarks":1100}`)
	expect(t, rec, http.StatusCreated, "")

	q := decode[openapi.Qualification](t, rec)
	if q.Level != "matric" || q.Percentage != 90 || q.Id == "" {
		t.Fatalf("qualification = %+v", q)
	}
	item := base + "/" + q.Id

	rec = do(t, h, http.MethodGet, base, tok, "")
	expect(t, rec, http.StatusOK, "")
	if list := decode[openapi.QualificationList](t, rec); len(list.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(list.Items))
	}

	rec = do(t, h, http.MethodPut, item, tok,
		`{"type":"fsc","board":"BISE Lahore","passingYear":2022,"obtainedMarks":550,"totalMarks":1100}`)
	expect(t, rec, http.StatusOK, "")
	if q := decode[openapi.Qualification](t, rec); q.Level != "intermediate" || q.Percentage != 50 {
		t.Fatalf("replaced = %+v", q)
	}

	// Another user cannot see or change it.
	expect(t, do(t, h, http.MethodDelete, item, other, ""), 404, "QUALIFICATION_NOT_FOUND")

	tests := []struct {
		name, method, path, body string
		status                   int
		code                     string
	}{
		{"marks over total", http.MethodPost, base, `{"type":"matric","board":"BISE","passingYear":2020,"obtainedMarks":1200,"totalMarks":1100}`, 400, httpx.CodeValidationFailed},
		{"unknown type", http.MethodPost, base, `{"type":"phd","board":"BISE","passingYear":2020,"obtainedMarks":1,"totalMarks":2}`, 400, httpx.CodeValidationFailed},
		{"bad id", http.MethodDelete, base + "/not-a-uuid", "", 400, ""},
		{"unknown id", http.MethodDelete, base + "/00000000-0000-4000-8000-000000000000", "", 404, "QUALIFICATION_NOT_FOUND"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expect(t, do(t, h, tt.method, tt.path, tok, tt.body), tt.status, tt.code)
		})
	}

	expect(t, do(t, h, http.MethodDelete, item, tok, ""), 204, "")
	expect(t, do(t, h, http.MethodDelete, item, tok, ""), 404, "QUALIFICATION_NOT_FOUND")
}
