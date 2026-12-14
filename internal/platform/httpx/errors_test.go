package httpx_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mac/fuuast_lms/internal/platform/httpx"
)

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) httpx.ErrorBody {
	t.Helper()

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}

	var body httpx.ErrorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}

	return body
}

func TestWriteErrorOmitsEmptyFields(t *testing.T) {
	rec := httptest.NewRecorder()
	httpx.WriteError(rec, http.StatusConflict, "EMAIL_TAKEN", "Email already registered", nil)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "fields") {
		t.Fatalf("body has fields key: %s", rec.Body.String())
	}

	body := decodeBody(t, rec)
	if body.Code != "EMAIL_TAKEN" || body.Message != "Email already registered" {
		t.Fatalf("body = %+v", body)
	}
}

func TestWriteErrorWithFields(t *testing.T) {
	rec := httptest.NewRecorder()
	fields := []httpx.FieldError{{Field: "email", Reason: "is required"}}
	httpx.WriteError(rec, http.StatusBadRequest, "VALIDATION_FAILED", "Invalid input", fields)

	body := decodeBody(t, rec)
	if len(body.Fields) != 1 || body.Fields[0] != fields[0] {
		t.Fatalf("fields = %+v, want %+v", body.Fields, fields)
	}
}

func TestRequestErrorHandler(t *testing.T) {
	// Strict servers wrap the decoder error, so wrap here too.
	wrap := func(err error) error { return fmt.Errorf("can't decode JSON body: %w", err) }

	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"too large", wrap(&http.MaxBytesError{Limit: 1}), 400, httpx.CodeRequestTooLarge},
		{"empty body", wrap(io.EOF), 400, httpx.CodeEmptyBody},
		{"syntax", wrap(&json.SyntaxError{}), 400, httpx.CodeMalformedJSON},
		{"truncated", wrap(io.ErrUnexpectedEOF), 400, httpx.CodeMalformedJSON},
		{"wrong type", wrap(&json.UnmarshalTypeError{Field: "x"}), 400, httpx.CodeInvalidFieldType},
		{"unknown", errors.New("boom"), 500, httpx.CodeInternalError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/x", nil)

			httpx.RequestErrorHandler(rec, req, tt.err)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if body := decodeBody(t, rec); body.Code != tt.wantCode {
				t.Fatalf("code = %q, want %q", body.Code, tt.wantCode)
			}
		})
	}
}

func TestRequestErrorHandlerRealDecodeErrors(t *testing.T) {
	type target struct {
		Age int `json:"age"`
	}

	tests := []struct {
		name     string
		body     string
		wantCode string
	}{
		{"empty", "", httpx.CodeEmptyBody},
		{"syntax", "{bad", httpx.CodeMalformedJSON},
		{"truncated", `{"age":`, httpx.CodeMalformedJSON},
		{"wrong type", `{"age":"ten"}`, httpx.CodeInvalidFieldType},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var v target
			err := json.NewDecoder(strings.NewReader(tt.body)).Decode(&v)
			if err == nil {
				t.Fatal("expected decode error")
			}

			rec := httptest.NewRecorder()
			httpx.RequestErrorHandler(rec, httptest.NewRequest(http.MethodPost, "/x", nil),
				fmt.Errorf("can't decode JSON body: %w", err))

			if body := decodeBody(t, rec); body.Code != tt.wantCode {
				t.Fatalf("code = %q, want %q", body.Code, tt.wantCode)
			}
		})
	}
}

func TestParamErrorHandler(t *testing.T) {
	rec := httptest.NewRecorder()
	httpx.ParamErrorHandler(rec, httptest.NewRequest(http.MethodGet, "/x", nil), errors.New("bad uuid"))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if body := decodeBody(t, rec); body.Code != httpx.CodeInvalidParameter {
		t.Fatalf("code = %q", body.Code)
	}
}

func TestResponseErrorHandlerHidesCause(t *testing.T) {
	rec := httptest.NewRecorder()
	httpx.ResponseErrorHandler(rec, httptest.NewRequest(http.MethodGet, "/x", nil), errors.New("secret detail"))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "secret detail") {
		t.Fatalf("cause leaked into body: %s", rec.Body.String())
	}
	if body := decodeBody(t, rec); body.Code != httpx.CodeInternalError {
		t.Fatalf("code = %q", body.Code)
	}
}
