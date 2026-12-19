package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	oapimw "github.com/oapi-codegen/nethttp-middleware"

	"github.com/mac/fuuast_lms/internal/platform/authctx"
)

const (
	CodeUnauthenticated = "UNAUTHENTICATED"
	CodeForbidden       = "FORBIDDEN"
	CodeBadRequest      = "BAD_REQUEST"
	CodeInternalError   = "INTERNAL_ERROR"
)

const maxJSONBodyBytes = 1 << 20 // 1 MiB

var ErrUnauthenticated = errors.New("unauthenticated")

type Authenticator interface {
	Authenticate(ctx context.Context, rawToken string) (authctx.Principal, error)
}

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

func WriteError(w http.ResponseWriter, status int, code, message string, details any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(ErrorBody{
		Code:    code,
		Message: message,
		Details: details,
	})
}

func WriteInternalError(w http.ResponseWriter) {
	WriteError(w, http.StatusInternalServerError, CodeInternalError, "Internal server error", nil)
}

func RequestErrorHandler(w http.ResponseWriter, r *http.Request, err error) {
	WriteError(w, http.StatusBadRequest, CodeBadRequest, err.Error(), nil)
}

func ResponseErrorHandler(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, ErrUnauthenticated) {
		w.Header().Set("WWW-Authenticate", "Bearer")
		WriteError(w, http.StatusUnauthorized, CodeUnauthenticated, "Authentication required", nil)
		return
	}
	WriteError(w, http.StatusBadRequest, CodeBadRequest, err.Error(), nil)
}

func ParamErrorHandler(w http.ResponseWriter, r *http.Request, err error) {
	WriteError(w, http.StatusBadRequest, CodeBadRequest, err.Error(), nil)
}

func LimitJSONBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
		}
		next.ServeHTTP(w, r)
	})
}

func RequestValidator(spec *openapi3.T) (func(http.Handler) http.Handler, error) {
	if spec == nil {
		return nil, fmt.Errorf("openapi spec is nil")
	}
	if spec.Servers != nil {
		for _, srv := range spec.Servers {
			if srv != nil && !strings.HasPrefix(srv.URL, "http") && !strings.HasPrefix(srv.URL, "/") {
				srv.URL = "/" + srv.URL
			}
		}
	}
	return oapimw.OapiRequestValidatorWithOptions(spec, &oapimw.Options{
		Options: openapi3filter.Options{
			AuthenticationFunc: openapi3filter.NoopAuthenticationFunc,
		},
		SilenceServersWarning: true,
	}), nil
}

func Guard(spec *openapi3.T, auth Authenticator) (func(http.Handler) http.Handler, error) {
	if spec == nil {
		return nil, fmt.Errorf("openapi spec is nil")
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if auth == nil || spec.Paths == nil {
				next.ServeHTTP(w, r)
				return
			}

			pathItem := spec.Paths.Find(r.URL.Path)
			if pathItem == nil {
				next.ServeHTTP(w, r)
				return
			}

			op := pathItem.GetOperation(r.Method)
			if op == nil {
				next.ServeHTTP(w, r)
				return
			}

			requiresAuth := op.Security != nil && len(*op.Security) > 0
			if !requiresAuth && op.Security == nil {
				requiresAuth = len(spec.Security) > 0
			}

			if !requiresAuth {
				next.ServeHTTP(w, r)
				return
			}

			scheme, token, found := strings.Cut(r.Header.Get("Authorization"), " ")
			if !found || !strings.EqualFold(strings.TrimSpace(scheme), "Bearer") || strings.TrimSpace(token) == "" {
				w.Header().Set("WWW-Authenticate", "Bearer")
				WriteError(w, http.StatusUnauthorized, CodeUnauthenticated, "Authentication required", nil)
				return
			}

			raw := strings.TrimSpace(token)
			principal, err := auth.Authenticate(r.Context(), raw)
			if err != nil {
				if errors.Is(err, ErrUnauthenticated) {
					w.Header().Set("WWW-Authenticate", "Bearer")
					WriteError(w, http.StatusUnauthorized, CodeUnauthenticated, "Authentication required", nil)
					return
				}
				WriteInternalError(w)
				return
			}

			ctx := authctx.WithPrincipal(r.Context(), principal)
			ctx = authctx.WithToken(ctx, raw)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}, nil
}
