// Package httpx holds the HTTP helpers shared by every module: one JSON
// writer, one error body, and the error handlers used by oapi-codegen
// strict servers.
package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
)

// Error codes shared by all modules.
const (
	CodeRequestTooLarge    = "REQUEST_TOO_LARGE"
	CodeEmptyBody          = "EMPTY_BODY"
	CodeMalformedJSON      = "MALFORMED_JSON"
	CodeInvalidFieldType   = "INVALID_FIELD_TYPE"
	CodeMultipleJSONValues = "MULTIPLE_JSON_VALUES"
	CodeInvalidParameter   = "INVALID_PARAMETER"
	CodeInternalError      = "INTERNAL_ERROR"
)

// FieldError names one invalid field and why it is invalid.
type FieldError struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

// ErrorBody is the single error response shape for the whole API.
type ErrorBody struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Fields  []FieldError `json:"fields,omitempty"`
}

// WriteJSON writes v as a JSON response with the given status.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("response encoding failed: %v", err)
	}
}

// WriteError writes the shared error body. fields may be nil.
func WriteError(w http.ResponseWriter, status int, code, message string, fields []FieldError) {
	WriteJSON(w, status, ErrorBody{Code: code, Message: message, Fields: fields})
}

// WriteInternalError writes a 500 without any detail about the cause.
func WriteInternalError(w http.ResponseWriter) {
	WriteError(w, http.StatusInternalServerError, CodeInternalError, "An internal error occurred", nil)
}

// RequestErrorHandler maps request body decoding failures to client
// errors. It matches the strict server RequestErrorHandlerFunc signature.
// Unknown failures are logged and reported as internal errors.
func RequestErrorHandler(w http.ResponseWriter, _ *http.Request, err error) {
	var (
		syntaxError   *json.SyntaxError
		typeError     *json.UnmarshalTypeError
		maxBytesError *http.MaxBytesError
		bad           = http.StatusBadRequest
	)

	switch {
	case errors.As(err, &maxBytesError):
		WriteError(w, bad, CodeRequestTooLarge, "Request body is too large", nil)

	case errors.Is(err, io.EOF):
		WriteError(w, bad, CodeEmptyBody, "Request body is required", nil)

	case errors.As(err, &syntaxError), errors.Is(err, io.ErrUnexpectedEOF):
		WriteError(w, bad, CodeMalformedJSON, "Request body is not valid JSON", nil)

	case errors.As(err, &typeError):
		WriteError(w, bad, CodeInvalidFieldType, "A field in the request body has an invalid type", nil)

	default:
		log.Printf("request body decoding failed: %v", err)
		WriteInternalError(w)
	}
}

// ParamErrorHandler reports path or query parameter binding failures.
// It matches the chi server ErrorHandlerFunc signature.
func ParamErrorHandler(w http.ResponseWriter, _ *http.Request, _ error) {
	WriteError(w, http.StatusBadRequest, CodeInvalidParameter, "A request parameter is invalid", nil)
}

// ResponseErrorHandler handles errors returned by strict handlers.
// Handlers map known domain errors to typed responses themselves, so
// anything reaching here is unexpected: log it and answer 500.
// It matches the strict server ResponseErrorHandlerFunc signature.
func ResponseErrorHandler(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("handler failed: %s %s: %v", r.Method, r.URL.Path, err)
	WriteInternalError(w)
}
