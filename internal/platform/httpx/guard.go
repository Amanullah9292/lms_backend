package httpx

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"sort"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-chi/chi/v5"

	"github.com/mac/fuuast_lms/internal/platform/authctx"
)

// knownTypes are the role names a spec may list in a security entry.
var knownTypes = []authctx.UserType{
	authctx.TypeSuperAdmin, authctx.TypeCampusAdmin, authctx.TypeUser, authctx.TypeStudent,
}

// policy is the auth rule of one operation.
type policy struct {
	public bool
	types  []authctx.UserType // empty: any authenticated user
}

// Guard returns a middleware that applies each operation's `security`
// from spec, using the Authenticate and RequireType checks:
//
//	security: []                           → public
//	security: [{bearerAuth: []}]            → any logged-in user
//	security: [{bearerAuth: [super_admin]}]       → super_admin only
//	security: [{bearerAuth: [student, super_admin]}] → either type
//
// An operation without `security` inherits the spec's top-level value.
// Several alternatives are combined: any type allowed by one of them is
// allowed. Only http bearer schemes are supported.
//
// Guard fails at startup on anything it cannot enforce exactly (unknown
// role, unsupported scheme, optional auth). At request time it matches
// the chi route pattern, so it must run after chi routing (for example
// as a generated ChiServerOptions middleware). A route not in the spec
// is denied.
func Guard(spec *openapi3.T, a Authenticator) (func(http.Handler) http.Handler, error) {
	if spec == nil {
		return nil, errors.New("guard: spec is nil")
	}
	if a == nil {
		return nil, errors.New("guard: authenticator is nil")
	}

	policies, err := buildPolicies(spec)
	if err != nil {
		return nil, fmt.Errorf("guard: %w", err)
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Method + " " + routePattern(r)

			pol, ok := policies[key]
			if !ok {
				log.Printf("guard: no auth rule for %s", key)
				WriteError(w, http.StatusForbidden, CodeForbidden, "You do not have permission for this action", nil)
				return
			}

			if pol.public {
				next.ServeHTTP(w, r)
				return
			}

			r, ok = authenticate(a, w, r)
			if !ok {
				return
			}

			if len(pol.types) > 0 && !requireType(w, r, pol.types) {
				return
			}

			next.ServeHTTP(w, r)
		})
	}, nil
}

func routePattern(r *http.Request) string {
	if rctx := chi.RouteContext(r.Context()); rctx != nil {
		return rctx.RoutePattern()
	}
	return ""
}

// buildPolicies reads every operation's effective security.
func buildPolicies(spec *openapi3.T) (map[string]policy, error) {
	bearer := bearerSchemes(spec)
	policies := make(map[string]policy)

	if spec.Paths == nil {
		return policies, nil
	}

	for path, item := range spec.Paths.Map() {
		for method, op := range item.Operations() {
			reqs := spec.Security
			if op.Security != nil {
				reqs = *op.Security
			}

			pol, err := toPolicy(reqs, bearer)
			if err != nil {
				return nil, fmt.Errorf("%s %s: %w", method, path, err)
			}

			policies[strings.ToUpper(method)+" "+path] = pol
		}
	}

	return policies, nil
}

// bearerSchemes names the security schemes of type http / bearer.
func bearerSchemes(spec *openapi3.T) map[string]bool {
	out := make(map[string]bool)
	if spec.Components == nil {
		return out
	}

	for name, ref := range spec.Components.SecuritySchemes {
		if ref != nil && ref.Value != nil &&
			ref.Value.Type == "http" && strings.EqualFold(ref.Value.Scheme, "bearer") {
			out[name] = true
		}
	}

	return out
}

func toPolicy(reqs openapi3.SecurityRequirements, bearer map[string]bool) (policy, error) {
	if len(reqs) == 0 {
		return policy{public: true}, nil
	}

	allowed := make(map[authctx.UserType]bool)
	anyUser := false

	for _, req := range reqs {
		if len(req) == 0 {
			return policy{}, errors.New("optional auth ({}) is not supported")
		}
		if len(req) > 1 {
			return policy{}, errors.New("combining several schemes is not supported")
		}

		for scheme, roles := range req {
			if !bearer[scheme] {
				return policy{}, fmt.Errorf("scheme %q is not an http bearer scheme", scheme)
			}
			if len(roles) == 0 {
				anyUser = true
			}
			for _, role := range roles {
				t := authctx.UserType(role)
				if !slices.Contains(knownTypes, t) {
					return policy{}, fmt.Errorf("unknown role %q", role)
				}
				allowed[t] = true
			}
		}
	}

	if anyUser {
		return policy{}, nil
	}

	types := make([]authctx.UserType, 0, len(allowed))
	for t := range allowed {
		types = append(types, t)
	}
	sort.Slice(types, func(i, j int) bool { return types[i] < types[j] })

	return policy{types: types}, nil
}
