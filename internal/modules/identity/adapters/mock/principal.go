package mock

import (
	"context"
	"errors"
	"fmt"

	"github.com/mac/fuuast_lms/internal/modules/identity/application"
	"github.com/mac/fuuast_lms/internal/platform/authctx"
	"github.com/mac/fuuast_lms/internal/platform/httpx"
)

// PrincipalResolver implements httpx.Authenticator for mock mode: it
// checks the token with the identity use case and adds the mock type.
// M2 replaces the type lookup with real roles.
type PrincipalResolver struct {
	auth  application.AuthUseCases
	types *UserTypes
}

var _ httpx.Authenticator = (*PrincipalResolver)(nil)

// NewPrincipalResolver wires the resolver.
func NewPrincipalResolver(auth application.AuthUseCases, types *UserTypes) *PrincipalResolver {
	return &PrincipalResolver{auth: auth, types: types}
}

// Authenticate returns the caller, or an error wrapping
// httpx.ErrUnauthenticated when the token is not usable.
func (p *PrincipalResolver) Authenticate(ctx context.Context, rawToken string) (authctx.Principal, error) {
	id, err := p.auth.Authenticate(ctx, rawToken)
	if errors.Is(err, application.ErrUnauthenticated) {
		return authctx.Principal{}, fmt.Errorf("identity: %w", httpx.ErrUnauthenticated)
	}
	if err != nil {
		return authctx.Principal{}, fmt.Errorf("identity authenticate: %w", err)
	}

	return authctx.Principal{
		UserID:     string(id),
		Type:       p.types.TypeOf(ctx, id),
		CampusCode: p.types.CampusOf(ctx, id),
	}, nil
}
