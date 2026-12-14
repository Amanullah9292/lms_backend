// Package authctx carries the authenticated caller through a request
// context. Auth middlewares store it; handlers read it.
//
// It lives in platform so every module can use it, and therefore uses
// plain strings instead of any module's ID types.
package authctx

import "context"

// UserType is a temporary label used by the role middlewares until M2
// replaces it with real roles.
type UserType string

const (
	TypeSuperAdmin  UserType = "super_admin"
	TypeCampusAdmin UserType = "campus_admin"
	TypeUser        UserType = "user"
	TypeStudent     UserType = "student"
)

// Principal is the authenticated caller. It never holds the password
// hash or the token.
//
// CampusCode is set only for TypeCampusAdmin: the campus it manages.
type Principal struct {
	UserID     string
	Type       UserType
	CampusCode string
}

// key is unexported so no other package can read or overwrite the value.
type key struct{}

// WithPrincipal returns a copy of ctx that carries p.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, key{}, p)
}

// PrincipalFrom returns the caller stored in ctx. ok is false when the
// request is not authenticated; callers should then answer 401.
func PrincipalFrom(ctx context.Context) (p Principal, ok bool) {
	p, ok = ctx.Value(key{}).(Principal)
	return p, ok
}

// tokenKey keys the raw bearer token, kept apart from Principal so the
// token is never copied around with the caller's identity.
type tokenKey struct{}

// WithToken returns a copy of ctx that carries the raw bearer token of
// an authenticated request. Only logout needs it (to block the token).
// Never log the value.
func WithToken(ctx context.Context, raw string) context.Context {
	return context.WithValue(ctx, tokenKey{}, raw)
}

// TokenFrom returns the raw bearer token stored by WithToken. ok is false
// when none is stored or it is empty.
func TokenFrom(ctx context.Context) (raw string, ok bool) {
	raw, ok = ctx.Value(tokenKey{}).(string)
	return raw, ok && raw != ""
}
