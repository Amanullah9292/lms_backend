package httpx

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/gorillamux"
	"github.com/google/uuid"
	nethttpmiddleware "github.com/oapi-codegen/nethttp-middleware"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
)

// Codes written by the request validator.
const (
	CodeValidationFailed     = "VALIDATION_FAILED"
	CodeUnsupportedMediaType = "UNSUPPORTED_MEDIA_TYPE"
	CodeRouteNotFound        = "ROUTE_NOT_FOUND"
)

// Prefix kin-openapi uses for a Content-Type the operation does not accept.
const invalidContentTypePrefix = "header Content-Type has unexpected value"

// RequestValidator returns a middleware that checks each request against
// spec: path and query parameters, body types, required fields, enums and,
// where a schema sets additionalProperties: false, unknown fields.
//
// Failures are written with the shared ErrorBody. Authentication in the
// spec is not checked here; auth middlewares do that.
//
// The spec's servers list is cleared so paths match on any host. Pass a
// spec value owned by the caller (generated GetSwagger returns a fresh one).
// The returned middleware is safe for concurrent use.
func RequestValidator(spec *openapi3.T) (func(http.Handler) http.Handler, error) {
	if spec == nil {
		return nil, errors.New("request validator: spec is nil")
	}

	spec.Servers = nil

	// Build the router once here so a broken spec returns an error
	// instead of the panic the middleware constructor would raise.
	if _, err := gorillamux.NewRouter(spec); err != nil {
		return nil, fmt.Errorf("request validator: build router: %w", err)
	}

	return nethttpmiddleware.OapiRequestValidatorWithOptions(spec, &nethttpmiddleware.Options{
		Options: openapi3filter.Options{
			AuthenticationFunc:  openapi3filter.NoopAuthenticationFunc,
			MultiError:          true,
			SkipSettingDefaults: true,
			// kin checks only date and date-time by default. Format
			// uuid is checked per validator, with no global state.
			SchemaValidationOptions: []openapi3.SchemaValidationOption{
				openapi3.WithStringFormatValidator("uuid", openapi3.NewCallbackValidator(uuid.Validate)),
			},
		},
		// Pass the original body on untouched.
		DiscardValidatedValue: true,
		DoNotValidateServers:  true,
		ErrorHandlerWithOpts:  writeValidationError,
	}), nil
}

func writeValidationError(
	_ context.Context,
	err error,
	w http.ResponseWriter,
	r *http.Request,
	opts nethttpmiddleware.ErrorHandlerOpts,
) {
	switch opts.StatusCode {
	case http.StatusNotFound:
		WriteError(w, http.StatusNotFound, CodeRouteNotFound, "Route not found", nil)
		return
	case http.StatusBadRequest:
	default:
		log.Printf("request validation failed: %s %s: %v", r.Method, r.URL.Path, err)
		WriteInternalError(w)
		return
	}

	c := collector{}
	c.walk(err)

	switch {
	case c.unsupportedMediaType:
		WriteError(w, http.StatusUnsupportedMediaType, CodeUnsupportedMediaType, "Content-Type must be application/json", nil)
	case c.emptyBody:
		WriteError(w, http.StatusBadRequest, CodeEmptyBody, "Request body is required", nil)
	case c.malformedBody:
		WriteError(w, http.StatusBadRequest, CodeMalformedJSON, "Request body is not valid JSON", nil)
	default:
		WriteError(w, http.StatusBadRequest, CodeValidationFailed, "Request is invalid", c.fields)
	}
}

// collector walks kin-openapi errors and turns them into field errors.
// Reasons are built from the schema only, never from the request value,
// so input such as a password never reaches the response.
type collector struct {
	fields               []FieldError
	emptyBody            bool
	malformedBody        bool
	unsupportedMediaType bool
}

func (c *collector) walk(err error) {
	switch e := err.(type) {
	case nil:
	case openapi3.MultiError:
		for _, inner := range e {
			c.walk(inner)
		}
	case *openapi3filter.RequestError:
		c.request(e)
	case *openapi3.SchemaError:
		c.schema(e)
	default:
		c.add("request", "is invalid")
	}
}

func (c *collector) request(e *openapi3filter.RequestError) {
	if e.Parameter != nil {
		field := e.Parameter.In + "." + e.Parameter.Name
		switch {
		case errors.Is(e.Err, openapi3filter.ErrInvalidRequired):
			c.add(field, "is required")
		default:
			c.add(field, leafReason(e.Err))
		}
		return
	}

	if e.RequestBody == nil {
		c.add("request", "is invalid")
		return
	}

	var parseErr *openapi3filter.ParseError
	switch {
	case e.Err == nil && strings.HasPrefix(e.Reason, invalidContentTypePrefix):
		c.unsupportedMediaType = true
	case errors.Is(e.Err, openapi3filter.ErrInvalidRequired):
		c.emptyBody = true
	case errors.As(e.Err, &parseErr):
		c.malformedBody = true
	default:
		c.body(e.Err)
	}
}

// body walks schema errors found in a request body error.
func (c *collector) body(err error) {
	switch e := err.(type) {
	case nil:
	case openapi3.MultiError:
		for _, inner := range e {
			c.body(inner)
		}
	case *openapi3.SchemaError:
		c.schema(e)
	default:
		c.add("body", "is invalid")
	}
}

// schema handles one SchemaError: a wrapper (has Origin) is opened up,
// a leaf becomes one or more field errors.
func (c *collector) schema(e *openapi3.SchemaError) {
	if e.Origin != nil {
		before := len(c.fields)
		c.body(errors.Unwrap(e.Origin))
		if len(c.fields) > before {
			return
		}
	}

	field := strings.Join(e.JSONPointer(), ".")

	var verr *jsonschema.ValidationError
	if !errors.As(e, &verr) {
		c.add(orBody(field), "is invalid")
		return
	}

	switch k := verr.ErrorKind.(type) {
	case *kind.Required:
		for _, name := range k.Missing {
			c.add(join(field, name), "is required")
		}
	case *kind.AdditionalProperties:
		for _, name := range k.Properties {
			c.add(join(field, name), "unknown field")
		}
	default:
		c.add(orBody(field), kindReason(verr.ErrorKind))
	}
}

func (c *collector) add(field, reason string) {
	c.fields = append(c.fields, FieldError{Field: field, Reason: reason})
}

// leafReason finds the schema reason inside a parameter error.
func leafReason(err error) string {
	var verr *jsonschema.ValidationError
	if errors.As(err, &verr) {
		for len(verr.Causes) == 1 {
			verr = verr.Causes[0]
		}
		return kindReason(verr.ErrorKind)
	}
	return "is invalid"
}

// kindReason describes a failed keyword using only schema values.
func kindReason(k jsonschema.ErrorKind) string {
	switch k := k.(type) {
	case *kind.Type:
		return "must be " + strings.Join(k.Want, " or ")
	case *kind.Enum:
		opts := make([]string, len(k.Want))
		for i, v := range k.Want {
			opts[i] = fmt.Sprint(v)
		}
		return "must be one of: " + strings.Join(opts, ", ")
	case *kind.Format:
		return "must be a valid " + k.Want
	case *kind.MinLength:
		return fmt.Sprintf("must be at least %d characters", k.Want)
	case *kind.MaxLength:
		return fmt.Sprintf("must be at most %d characters", k.Want)
	case *kind.Minimum:
		return "must be at least " + k.Want.RatString()
	case *kind.Maximum:
		return "must be at most " + k.Want.RatString()
	case *kind.Pattern:
		return "has an invalid format"
	default:
		return "is invalid"
	}
}

func join(parent, name string) string {
	if parent == "" {
		return name
	}
	return parent + "." + name
}

func orBody(field string) string {
	if field == "" {
		return "body"
	}
	return field
}
