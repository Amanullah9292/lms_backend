package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	identityapp "github.com/mac/fuuast_lms/internal/modules/identity/application"
	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
	"github.com/mac/fuuast_lms/internal/platform/authctx"
	"github.com/mac/fuuast_lms/internal/platform/httpx"
)

type Authenticator struct {
	auth  *identityapp.AuthService
	users identityapp.UserRepository
}

func NewAuthenticator(auth *identityapp.AuthService, users identityapp.UserRepository) *Authenticator {
	return &Authenticator{auth: auth, users: users}
}

func (a *Authenticator) Authenticate(ctx context.Context, rawToken string) (authctx.Principal, error) {
	tokenStr := strings.TrimSpace(rawToken)
	if tokenStr == "" {
		return authctx.Principal{}, httpx.ErrUnauthenticated
	}

	userID, err := a.auth.Authenticate(ctx, tokenStr)
	if err != nil {
		if errors.Is(err, identityapp.ErrUnauthenticated) || errors.Is(err, domain.ErrUnauthenticated) {
			return authctx.Principal{}, httpx.ErrUnauthenticated
		}
		return authctx.Principal{}, err
	}

	user, err := a.users.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return authctx.Principal{}, httpx.ErrUnauthenticated
		}
		return authctx.Principal{}, err
	}

	if user.Status != domain.UserActive {
		return authctx.Principal{}, httpx.ErrUnauthenticated
	}

	return authctx.Principal{
		UserID: string(userID),
		Type:   authctx.TypeUser,
	}, nil
}

func (a *Authenticator) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, ok := extractBearerToken(r.Header.Get("Authorization"))
		if !ok {
			writeUnauthorized(w)
			return
		}

		principal, err := a.Authenticate(r.Context(), raw)
		switch {
		case err == nil:
			ctx := authctx.WithPrincipal(r.Context(), principal)
			ctx = authctx.WithToken(ctx, raw)
			next.ServeHTTP(w, r.WithContext(ctx))
		case errors.Is(err, httpx.ErrUnauthenticated):
			writeUnauthorized(w)
		default:
			httpx.WriteInternalError(w)
		}
	})
}

func extractBearerToken(header string) (string, bool) {
	scheme, token, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(strings.TrimSpace(scheme), "Bearer") {
		return "", false
	}
	token = strings.TrimSpace(token)
	return token, token != ""
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"code":    httpx.CodeUnauthenticated,
		"message": "Authentication required",
	})
}
