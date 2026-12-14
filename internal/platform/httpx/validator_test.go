package httpx_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/mac/fuuast_lms/internal/platform/httpx"
)

const testSpec = `
openapi: 3.1.0
info: {title: test, version: "1"}
servers:
  - url: https://api.example.com
paths:
  /items:
    post:
      operationId: addItem
      security: [{bearerAuth: []}]
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              additionalProperties: false
              required: [name, kind]
              properties:
                name: {type: string, maxLength: 5}
                kind: {type: string, enum: [a, b]}
                count: {type: integer, minimum: 1}
                secret: {type: string, minLength: 8}
                nested:
                  type: object
                  additionalProperties: false
                  required: [city]
                  properties:
                    city: {type: string}
      responses:
        "204": {description: ok}
  /items/{itemId}:
    get:
      operationId: getItem
      parameters:
        - {name: itemId, in: path, required: true, schema: {type: string, format: uuid}}
        - {name: limit, in: query, schema: {type: integer, maximum: 50}}
      responses:
        "204": {description: ok}
components:
  securitySchemes:
    bearerAuth: {type: http, scheme: bearer}
`

func newValidator(t *testing.T) func(http.Handler) http.Handler {
	t.Helper()

	spec, err := openapi3.NewLoader().LoadFromData([]byte(testSpec))
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}

	mw, err := httpx.RequestValidator(spec)
	if err != nil {
		t.Fatalf("RequestValidator: %v", err)
	}

	return mw
}

func TestRequestValidatorRejects(t *testing.T) {
	validate := newValidator(t)

	tests := []struct {
		name        string
		method      string
		target      string
		contentType string
		body        string
		wantStatus  int
		wantCode    string
		wantFields  []httpx.FieldError
	}{
		{
			name: "unknown field", method: "POST", target: "/items",
			body:       `{"name":"x","kind":"a","extra":1}`,
			wantStatus: 400, wantCode: httpx.CodeValidationFailed,
			wantFields: []httpx.FieldError{{Field: "extra", Reason: "unknown field"}},
		},
		{
			name: "missing required", method: "POST", target: "/items",
			body:       `{"name":"x"}`,
			wantStatus: 400, wantCode: httpx.CodeValidationFailed,
			wantFields: []httpx.FieldError{{Field: "kind", Reason: "is required"}},
		},
		{
			name: "wrong type", method: "POST", target: "/items",
			body:       `{"name":"x","kind":"a","count":"many"}`,
			wantStatus: 400, wantCode: httpx.CodeValidationFailed,
			wantFields: []httpx.FieldError{{Field: "count", Reason: "must be integer"}},
		},
		{
			name: "bad enum", method: "POST", target: "/items",
			body:       `{"name":"x","kind":"z"}`,
			wantStatus: 400, wantCode: httpx.CodeValidationFailed,
			wantFields: []httpx.FieldError{{Field: "kind", Reason: "must be one of: a, b"}},
		},
		{
			name: "nested fields", method: "POST", target: "/items",
			body:       `{"name":"x","kind":"a","nested":{"zip":1}}`,
			wantStatus: 400, wantCode: httpx.CodeValidationFailed,
			wantFields: []httpx.FieldError{
				{Field: "nested.city", Reason: "is required"},
				{Field: "nested.zip", Reason: "unknown field"},
			},
		},
		{
			name: "all errors at once", method: "POST", target: "/items",
			body:       `{"name":"toolong","count":0}`,
			wantStatus: 400, wantCode: httpx.CodeValidationFailed,
			wantFields: []httpx.FieldError{
				{Field: "count", Reason: "must be at least 1"},
				{Field: "kind", Reason: "is required"},
				{Field: "name", Reason: "must be at most 5 characters"},
			},
		},
		{
			name: "empty body", method: "POST", target: "/items",
			body: "", wantStatus: 400, wantCode: httpx.CodeEmptyBody,
		},
		{
			name: "malformed body", method: "POST", target: "/items",
			body: `{bad`, wantStatus: 400, wantCode: httpx.CodeMalformedJSON,
		},
		{
			name: "wrong content type", method: "POST", target: "/items",
			contentType: "text/plain", body: `{"name":"x","kind":"a"}`,
			wantStatus: 415, wantCode: httpx.CodeUnsupportedMediaType,
		},
		{
			name: "bad path param", method: "GET", target: "/items/not-a-uuid",
			wantStatus: 400, wantCode: httpx.CodeValidationFailed,
			wantFields: []httpx.FieldError{{Field: "path.itemId", Reason: "must be a valid uuid"}},
		},
		{
			name: "bad query param", method: "GET", target: "/items/0b0e3c1a-4a43-4f5c-9a55-2f0e7d1e2b3c?limit=99",
			wantStatus: 400, wantCode: httpx.CodeValidationFailed,
			wantFields: []httpx.FieldError{{Field: "query.limit", Reason: "must be at most 50"}},
		},
		{
			name: "unknown route", method: "GET", target: "/nope",
			wantStatus: 404, wantCode: httpx.CodeRouteNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				t.Fatal("next handler must not run")
			})

			req := httptest.NewRequest(tt.method, tt.target, strings.NewReader(tt.body))
			ct := tt.contentType
			if ct == "" && tt.method == http.MethodPost {
				ct = "application/json"
			}
			if ct != "" {
				req.Header.Set("Content-Type", ct)
			}

			rec := httptest.NewRecorder()
			validate(next).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tt.wantStatus, rec.Body.String())
			}

			body := decodeBody(t, rec)
			if body.Code != tt.wantCode {
				t.Fatalf("code = %q, want %q", body.Code, tt.wantCode)
			}

			got := slices.Clone(body.Fields)
			slices.SortFunc(got, func(a, b httpx.FieldError) int { return strings.Compare(a.Field, b.Field) })
			if !slices.Equal(got, tt.wantFields) {
				t.Fatalf("fields = %+v, want %+v", got, tt.wantFields)
			}
		})
	}
}

func TestRequestValidatorDoesNotEchoValues(t *testing.T) {
	validate := newValidator(t)
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})

	req := httptest.NewRequest(http.MethodPost, "/items",
		strings.NewReader(`{"name":"x","kind":"a","secret":"hunter2"}`))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	validate(next).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "hunter2") {
		t.Fatalf("input value leaked into response: %s", rec.Body.String())
	}
}

func TestRequestValidatorPassesValidRequest(t *testing.T) {
	validate := newValidator(t)

	const payload = `{"name":"x","kind":"a","nested":{"city":"K"}}`

	var got string
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		got = string(b)
		w.WriteHeader(http.StatusNoContent)
	})

	// No Authorization header: the spec's security is not checked here.
	req := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	validate(next).ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204 (body %s)", rec.Code, rec.Body.String())
	}
	if got != payload {
		t.Fatalf("handler body = %q, want original %q", got, payload)
	}
}

func TestRequestValidatorNilSpec(t *testing.T) {
	if _, err := httpx.RequestValidator(nil); err == nil {
		t.Fatal("expected error for nil spec")
	}
}
