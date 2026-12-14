package httpadapter_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	httpadapter "github.com/mac/fuuast_lms/internal/modules/campus/adapters/http"
	openapi "github.com/mac/fuuast_lms/internal/modules/campus/adapters/http/generated"
	"github.com/mac/fuuast_lms/internal/modules/campus/adapters/mock"
	"github.com/mac/fuuast_lms/internal/modules/campus/application"
	"github.com/mac/fuuast_lms/internal/platform/authctx"
	"github.com/mac/fuuast_lms/internal/platform/httpx"
)

// fakeAuth maps fixed tokens to callers.
type fakeAuth struct{}

func (fakeAuth) Authenticate(_ context.Context, token string) (authctx.Principal, error) {
	switch token {
	case "super":
		return authctx.Principal{UserID: "u-super", Type: authctx.TypeSuperAdmin}, nil
	case "pbk":
		return authctx.Principal{UserID: "u-pbk", Type: authctx.TypeCampusAdmin, CampusCode: "PBK001"}, nil
	case "isb":
		return authctx.Principal{UserID: "u-isb", Type: authctx.TypeCampusAdmin, CampusCode: "ISB001"}, nil
	case "student":
		return authctx.Principal{UserID: "u-student", Type: authctx.TypeStudent}, nil
	default:
		return authctx.Principal{}, fmt.Errorf("fake: %w", httpx.ErrUnauthenticated)
	}
}

// newServer builds the same chain as cmd/api, plus the guard:
// guard → body limit → validator → strict handler.
func newServer(t *testing.T) http.Handler {
	t.Helper()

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

	guard, err := httpx.Guard(guardSpec, fakeAuth{})
	if err != nil {
		t.Fatalf("guard: %v", err)
	}

	service := application.NewService(mock.NewRepository(), mock.NewPasswordHasher())

	router := chi.NewRouter()

	return openapi.HandlerWithOptions(
		openapi.NewStrictHandlerWithOptions(
			httpadapter.NewHandler(service),
			nil,
			openapi.StrictHTTPServerOptions{
				RequestErrorHandlerFunc:  httpx.RequestErrorHandler,
				ResponseErrorHandlerFunc: httpx.ResponseErrorHandler,
			},
		),
		openapi.ChiServerOptions{
			BaseRouter:       router,
			Middlewares:      []openapi.MiddlewareFunc{validator, httpx.LimitJSONBody, guard},
			ErrorHandlerFunc: httpx.ParamErrorHandler,
		},
	)
}

type response struct {
	status int
	body   map[string]any
	raw    string
}

func do(t *testing.T, h http.Handler, method, path, token, body string) response {
	t.Helper()

	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	res := response{status: rec.Code, raw: rec.Body.String()}
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &res.body); err != nil {
			t.Fatalf("%s %s: body is not JSON: %q", method, path, res.raw)
		}
	}

	return res
}

func expect(t *testing.T, r response, status int, code string) {
	t.Helper()

	if r.status != status {
		t.Fatalf("status = %d, want %d; body %s", r.status, status, r.raw)
	}

	if code != "" && r.body["code"] != code {
		t.Fatalf("code = %v, want %s; body %s", r.body["code"], code, r.raw)
	}
}

func campusField(t *testing.T, r response, field string) any {
	t.Helper()

	campus, ok := r.body["campus"].(map[string]any)
	if !ok {
		t.Fatalf("no campus in body: %s", r.raw)
	}

	return campus[field]
}

const createBody = `{
  "campus": {
    "code": "%s",
    "name": "Peshawar Campus",
    "location": {"address": "Main Road", "city": "Peshawar", "region": "KP", "country": "Pakistan"},
    "area": {"value": 10, "unit": "acres"},
    "contact": {"email": "info@pbk.example.edu"}
  },
  "administrator": {"name": "Campus Admin", "adminId": "%s", "password": "a-long-mock-password"}
}`

func create(code, adminID string) string {
	return fmt.Sprintf(createBody, code, adminID)
}

func TestCreateAndRoles(t *testing.T) {
	h := newServer(t)

	expect(t, do(t, h, "POST", "/api/v1/campuses", "", create("PBK001", "admin.pbk")), 401, httpx.CodeUnauthenticated)
	expect(t, do(t, h, "POST", "/api/v1/campuses", "pbk", create("PBK001", "admin.pbk")), 403, httpx.CodeForbidden)
	expect(t, do(t, h, "POST", "/api/v1/campuses", "student", create("PBK001", "admin.pbk")), 403, httpx.CodeForbidden)

	r := do(t, h, "POST", "/api/v1/campuses", "super", create("PBK001", "admin.pbk"))
	expect(t, r, 201, "")

	if got := campusField(t, r, "status"); got != "active" {
		t.Errorf("status = %v, want active", got)
	}

	if _, ok := r.body["campus"].(map[string]any)["id"]; ok {
		t.Error("campus has an id field; the code is the ID")
	}

	admin := r.body["administrator"].(map[string]any)
	if admin["campusCode"] != "PBK001" {
		t.Errorf("administrator campusCode = %v, want PBK001", admin["campusCode"])
	}

	for _, secret := range []string{"password", "a-long-mock-password", "mock-only-", "PasswordHash"} {
		if strings.Contains(r.raw, secret) {
			t.Errorf("response leaks %q: %s", secret, r.raw)
		}
	}

	expect(t, do(t, h, "POST", "/api/v1/campuses", "super", create("PBK001", "other.admin")), 409, "CAMPUS_CODE_EXISTS")
}

func TestCreateValidation(t *testing.T) {
	h := newServer(t)

	expect(t, do(t, h, "POST", "/api/v1/campuses", "super", create("pbk001", "admin.pbk")), 400, httpx.CodeValidationFailed)
	expect(t, do(t, h, "POST", "/api/v1/campuses", "super", create("PBK01", "admin.pbk")), 400, httpx.CodeValidationFailed)

	unknown := strings.Replace(create("PBK001", "admin.pbk"), `"name": "Peshawar Campus"`, `"name": "Peshawar Campus", "extra": 1`, 1)
	expect(t, do(t, h, "POST", "/api/v1/campuses", "super", unknown), 400, httpx.CodeValidationFailed)

	expect(t, do(t, h, "POST", "/api/v1/campuses", "super", "{"), 400, httpx.CodeMalformedJSON)
}

func TestReadAndUpdateRules(t *testing.T) {
	h := newServer(t)

	expect(t, do(t, h, "POST", "/api/v1/campuses", "super", create("PBK001", "admin.pbk")), 201, "")
	expect(t, do(t, h, "POST", "/api/v1/campuses", "super", create("ISB001", "admin.isb")), 201, "")

	// Campus admins see every campus.
	expect(t, do(t, h, "GET", "/api/v1/campuses/PBK001", "isb", ""), 200, "")

	list := do(t, h, "GET", "/api/v1/campuses?page=1&pageSize=10", "pbk", "")
	expect(t, list, 200, "")
	if list.body["total"] != float64(2) {
		t.Errorf("total = %v, want 2", list.body["total"])
	}

	expect(t, do(t, h, "GET", "/api/v1/campuses", "student", ""), 403, httpx.CodeForbidden)
	expect(t, do(t, h, "GET", "/api/v1/campuses/ISB999", "super", ""), 404, "CAMPUS_NOT_FOUND")
	expect(t, do(t, h, "GET", "/api/v1/campuses/pbk001", "super", ""), 400, httpx.CodeValidationFailed)

	// Campus admins change only their own campus.
	rename := `{"name": "Renamed Campus"}`
	expect(t, do(t, h, "PATCH", "/api/v1/campuses/PBK001", "isb", rename), 403, httpx.CodeForbidden)

	r := do(t, h, "PATCH", "/api/v1/campuses/PBK001", "pbk", rename)
	expect(t, r, 200, "")
	if got := campusField(t, r, "name"); got != "Renamed Campus" {
		t.Errorf("name = %v, want Renamed Campus", got)
	}
	if got := campusField(t, r, "code"); got != "PBK001" {
		t.Errorf("rename changed code to %v", got)
	}

	expect(t, do(t, h, "PATCH", "/api/v1/campuses/ISB001", "super", rename), 200, "")

	// "" clears the email; omitted phone is unchanged.
	r = do(t, h, "PATCH", "/api/v1/campuses/PBK001", "pbk", `{"contact": {"email": ""}}`)
	expect(t, r, 200, "")
	contact := campusField(t, r, "contact").(map[string]any)
	if _, ok := contact["email"]; ok {
		t.Errorf("email not cleared: %v", contact)
	}

	expect(t, do(t, h, "PATCH", "/api/v1/campuses/PBK001", "pbk", `{}`), 400, httpx.CodeValidationFailed)
}

func TestDeactivateAndActivate(t *testing.T) {
	h := newServer(t)

	expect(t, do(t, h, "POST", "/api/v1/campuses", "super", create("PBK001", "admin.pbk")), 201, "")

	expect(t, do(t, h, "DELETE", "/api/v1/campuses/PBK001", "pbk", ""), 403, httpx.CodeForbidden)
	expect(t, do(t, h, "POST", "/api/v1/campuses/PBK001/activate", "pbk", ""), 403, httpx.CodeForbidden)

	r := do(t, h, "DELETE", "/api/v1/campuses/PBK001", "super", "")
	expect(t, r, 204, "")
	if r.raw != "" {
		t.Errorf("204 has a body: %q", r.raw)
	}

	// Still visible, marked inactive.
	r = do(t, h, "GET", "/api/v1/campuses/PBK001", "pbk", "")
	expect(t, r, 200, "")
	if got := campusField(t, r, "status"); got != "inactive" {
		t.Errorf("status = %v, want inactive", got)
	}

	expect(t, do(t, h, "PATCH", "/api/v1/campuses/PBK001", "super", `{"name": "New Name"}`), 409, "CAMPUS_INACTIVE")

	// Deactivating twice is not an error.
	expect(t, do(t, h, "DELETE", "/api/v1/campuses/PBK001", "super", ""), 204, "")

	r = do(t, h, "POST", "/api/v1/campuses/PBK001/activate", "super", "")
	expect(t, r, 200, "")
	if got := campusField(t, r, "status"); got != "active" {
		t.Errorf("status = %v, want active", got)
	}
	if got := campusField(t, r, "name"); got != "Peshawar Campus" {
		t.Errorf("name = %v, want previous details kept", got)
	}

	expect(t, do(t, h, "DELETE", "/api/v1/campuses/ISB999", "super", ""), 404, "CAMPUS_NOT_FOUND")
}
