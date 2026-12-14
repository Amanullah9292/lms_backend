package mock

import (
	"context"
	"log"

	"github.com/mac/fuuast_lms/internal/modules/identity/application"
	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
)

// LoggingAuth wraps AuthUseCases and logs each successful login in mock
// mode. It never logs the password or the token. The email is logged
// only for seeded mock accounts; other users are logged by ID so real
// emails stay out of the logs.
type LoggingAuth struct {
	next   application.AuthUseCases
	types  *UserTypes
	logger *log.Logger
}

var _ application.AuthUseCases = (*LoggingAuth)(nil)

// NewLoggingAuth wraps next. logger may be nil, then log.Default is used.
func NewLoggingAuth(next application.AuthUseCases, types *UserTypes, logger *log.Logger) *LoggingAuth {
	if logger == nil {
		logger = log.Default()
	}

	return &LoggingAuth{next: next, types: types, logger: logger}
}

// Login delegates, then logs on success only.
func (a *LoggingAuth) Login(ctx context.Context, email, password string) (application.Session, error) {
	sess, err := a.next.Login(ctx, email, password)
	if err != nil {
		return sess, err
	}

	typ := a.types.TypeOf(ctx, sess.UserID)

	if normalized, nerr := domain.NormalizeEmail(email); nerr == nil && isSeededEmail(normalized) {
		a.logger.Printf("[MOCK] login ok: %s (%s)", normalized, typ)
	} else {
		a.logger.Printf("[MOCK] login ok: user %s (%s)", sess.UserID, typ)
	}

	return sess, nil
}

// SignUp delegates unchanged.
func (a *LoggingAuth) SignUp(ctx context.Context, in application.SignUpInput) (application.Account, error) {
	return a.next.SignUp(ctx, in)
}

// Logout delegates unchanged.
func (a *LoggingAuth) Logout(ctx context.Context, rawToken string) error {
	return a.next.Logout(ctx, rawToken)
}

// Authenticate delegates unchanged.
func (a *LoggingAuth) Authenticate(ctx context.Context, rawToken string) (domain.UserID, error) {
	return a.next.Authenticate(ctx, rawToken)
}
