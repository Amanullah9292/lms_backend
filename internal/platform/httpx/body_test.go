package httpx_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mac/fuuast_lms/internal/platform/httpx"
)

func TestLimitJSONBody(t *testing.T) {
	tests := []struct {
		name         string
		body         string
		wantPassed   bool
		wantCode     string
		wantNextBody string
	}{
		{name: "single object", body: `{"a":1}`, wantPassed: true, wantNextBody: `{"a":1}`},
		{name: "trailing whitespace", body: "{\"a\":1}\n  ", wantPassed: true, wantNextBody: "{\"a\":1}\n  "},
		{name: "empty passes to decoder", body: "", wantPassed: true, wantNextBody: ""},
		{name: "malformed passes to decoder", body: "{bad", wantPassed: true, wantNextBody: "{bad"},
		{name: "two objects", body: `{"a":1}{"b":2}`, wantCode: httpx.CodeMultipleJSONValues},
		{name: "trailing garbage", body: `{"a":1} x`, wantCode: httpx.CodeMalformedJSON},
		{name: "too large", body: `"` + strings.Repeat("a", httpx.MaxBodyBytes) + `"`, wantCode: httpx.CodeRequestTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var passed bool
			var nextBody string

			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				passed = true
				b, err := io.ReadAll(r.Body)
				if err != nil {
					t.Fatalf("read body in next: %v", err)
				}
				nextBody = string(b)
				w.WriteHeader(http.StatusNoContent)
			})

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(tt.body))
			httpx.LimitJSONBody(next).ServeHTTP(rec, req)

			if passed != tt.wantPassed {
				t.Fatalf("passed = %v, want %v (status %d, body %s)", passed, tt.wantPassed, rec.Code, rec.Body.String())
			}

			if tt.wantPassed {
				if nextBody != tt.wantNextBody {
					t.Fatalf("next body = %q, want %q", nextBody, tt.wantNextBody)
				}
				return
			}

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", rec.Code)
			}
			if body := decodeBody(t, rec); body.Code != tt.wantCode {
				t.Fatalf("code = %q, want %q", body.Code, tt.wantCode)
			}
		})
	}
}

func TestLimitJSONBodyNoBody(t *testing.T) {
	var passed bool
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { passed = true })

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	httpx.LimitJSONBody(next).ServeHTTP(httptest.NewRecorder(), req)

	if !passed {
		t.Fatal("GET without body was blocked")
	}
}
