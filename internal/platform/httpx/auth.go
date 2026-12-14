package httpx

import (
	"context"
	"errors"
	"log"
	"net/http"
	"slices"
	"strings"

	"github.com/mac/fuuast_lms/internal/platform/authctx"
)

// Codes written by the auth middlewares.
const (
	CodeUnauthenticated = "UNAUTHENTICATED"
	CodeForbidden       = "FORBIDDEN"
)

// ErrUnauthenticated is returned by an Authenticator when the token is
// missing, invalid, expired, revoked or its user is unusable. Any other
// error is treated as an internal failure.
var ErrUnauthenticated = errors.New("unauthenticated")

// Authenticator turns a raw bearer token into the calling user.
// Modules implement it; the auth middlewares consume it.
type Authenticator interface {
	Authenticate(ctx context.Context, rawToken string) (authctx.Principal, error)
}

// Authenticate is a middleware that requires a valid bearer token and
// stores the caller with authctx.WithPrincipal and the raw token with
// authctx.WithToken.
func Authenticate(a Authenticator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r, ok := authenticate(a, w, r); ok {
				next.ServeHTTP(w, r)
			}
		})
	}
}

// RequireType is a middleware that lets the request through only when
// the caller (stored by Authenticate) has one of types. There is no
// hierarchy: list every type that is allowed.
func RequireType(types ...authctx.UserType) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if requireType(w, r, types) {
				next.ServeHTTP(w, r)
			}
		})
	}
}

// One middleware per user type. M2 replaces these with role checks.
var (
	RequireSuperAdmin  = RequireType(authctx.TypeSuperAdmin)
	RequireCampusAdmin = RequireType(authctx.TypeCampusAdmin)
	RequireUser        = RequireType(authctx.TypeUser)
	RequireStudent     = RequireType(authctx.TypeStudent)
)

// authenticate checks the bearer token. On success it returns the request
// carrying the principal; otherwise it has written the error response.
func authenticate(a Authenticator, w http.ResponseWriter, r *http.Request) (*http.Request, bool) {
	raw, ok := bearerToken(r)
	if !ok {
		writeUnauthenticated(w)
		return r, false
	}

	p, err := a.Authenticate(r.Context(), raw)
	switch {
	case err == nil:
		ctx := authctx.WithPrincipal(r.Context(), p)
		ctx = authctx.WithToken(ctx, raw)
		return r.WithContext(ctx), true
	case errors.Is(err, ErrUnauthenticated):
		writeUnauthenticated(w)
	default:
		log.Printf("authenticate failed: %s %s: %v", r.Method, r.URL.Path, err)
		WriteInternalError(w)
	}

	return r, false
}

// requireType reports whether the caller has one of types, writing 401
// or 403 when not.
func requireType(w http.ResponseWriter, r *http.Request, types []authctx.UserType) bool {
	p, ok := authctx.PrincipalFrom(r.Context())
	if !ok {
		writeUnauthenticated(w)
		return false
	}

	if !slices.Contains(types, p.Type) {
		WriteError(w, http.StatusForbidden, CodeForbidden, "You do not have permission for this action", nil)
		return false
	}

	return true
}

// bearerToken reads "Authorization: Bearer <token>". The scheme is
// matched case-insensitively, as RFC 9110 requires.
func bearerToken(r *http.Request) (string, bool) {
	scheme, token, found := strings.Cut(r.Header.Get("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}

	token = strings.TrimSpace(token)

	return token, token != ""
}

func writeUnauthenticated(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	WriteError(w, http.StatusUnauthorized, CodeUnauthenticated, "Authentication required", nil)
}
