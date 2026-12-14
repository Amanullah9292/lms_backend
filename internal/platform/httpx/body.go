package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// MaxBodyBytes is the largest request body any route accepts.
const MaxBodyBytes = 1 << 20

// LimitJSONBody is a middleware that reads the request body (up to
// MaxBodyBytes) and rejects a body holding more than one JSON value or
// trailing garbage. The strict server decoder stops after the first
// value and would otherwise ignore the rest.
//
// Bodies that are empty or whose first value is invalid pass through
// unchanged, so the strict decoder reports them via RequestErrorHandler.
// The body is restored so the next handler can read it again.
func LimitJSONBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body == nil || r.Body == http.NoBody {
			next.ServeHTTP(w, r)
			return
		}

		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBodyBytes))
		if err != nil {
			var maxBytesError *http.MaxBytesError
			if errors.As(err, &maxBytesError) {
				WriteError(w, http.StatusBadRequest, CodeRequestTooLarge, "Request body is too large", nil)
				return
			}

			WriteError(w, http.StatusBadRequest, CodeMalformedJSON, "Request body could not be read", nil)
			return
		}

		if code, message, bad := checkSingleValue(raw); bad {
			WriteError(w, http.StatusBadRequest, code, message, nil)
			return
		}

		r.Body = io.NopCloser(bytes.NewReader(raw))
		next.ServeHTTP(w, r)
	})
}

// checkSingleValue reports a problem only when the first JSON value is
// valid and something follows it.
func checkSingleValue(raw []byte) (code, message string, bad bool) {
	decoder := json.NewDecoder(bytes.NewReader(raw))

	if err := decoder.Decode(&json.RawMessage{}); err != nil {
		return "", "", false
	}

	// RawMessage accepts any value, so a second value is detected here.
	err := decoder.Decode(&json.RawMessage{})
	switch {
	case errors.Is(err, io.EOF):
		return "", "", false
	case err == nil:
		return CodeMultipleJSONValues, "Request body must contain a single JSON value", true
	default:
		return CodeMalformedJSON, "Request body is not valid JSON", true
	}
}
