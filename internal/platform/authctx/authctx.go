package authctx

import "context"

type UserType string

const (
	TypeUser        UserType = "user"
	TypeStudent     UserType = "student"
	TypeCampusAdmin UserType = "campus_admin"
	TypeSuperAdmin  UserType = "super_admin"
)

type Principal struct {
	UserID     string
	Type       UserType
	CampusCode string
}

type ctxKey string

const (
	principalKey ctxKey = "authctx.principal"
	tokenKey     ctxKey = "authctx.token"
)

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey, p)
}

func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey).(Principal)
	return p, ok
}

func WithToken(ctx context.Context, raw string) context.Context {
	return context.WithValue(ctx, tokenKey, raw)
}

func TokenFrom(ctx context.Context) (string, bool) {
	tok, ok := ctx.Value(tokenKey).(string)
	return tok, ok
}
