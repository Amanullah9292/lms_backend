package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
	"github.com/mac/fuuast_lms/internal/platform/security"
)

var _ AuthUseCases = (*AuthService)(nil)

const dummyPassword = "dummy-password-for-timing"

type AuthService struct {
	users     UserRepository
	hasher    PasswordHasher
	issuer    TokenIssuer
	verifier  TokenVerifier
	blocklist TokenBlocklist
	now       func() time.Time
	newID     func() string
	dummyHash string
}

func NewAuthService(
	ctx context.Context,
	users UserRepository,
	hasher PasswordHasher,
	issuer TokenIssuer,
	verifier TokenVerifier,
	blocklist TokenBlocklist,
	now func() time.Time,
	newID func() string,
) (*AuthService, error) {
	if now == nil {
		now = time.Now
	}
	if newID == nil {
		newID = uuid.NewString
	}

	dummyHash, err := hasher.Hash(ctx, dummyPassword)
	if err != nil {
		return nil, fmt.Errorf("hash dummy password: %w", err)
	}

	return &AuthService{
		users:     users,
		hasher:    hasher,
		issuer:    issuer,
		verifier:  verifier,
		blocklist: blocklist,
		now:       now,
		newID:     newID,
		dummyHash: dummyHash,
	}, nil
}

func (s *AuthService) SignUp(ctx context.Context, in SignUpInput) (Account, error) {
	email, fullName, err := validateSignUp(in)
	if err != nil {
		return Account{}, err
	}

	hash, err := s.hasher.Hash(ctx, in.Password)
	if err != nil {
		return Account{}, fmt.Errorf("hash password: %w", err)
	}

	user := domain.User{
		ID:           domain.UserID(s.newID()),
		Email:        email,
		FullName:     fullName,
		PasswordHash: hash,
		Status:       domain.UserActive,
	}

	if err := s.users.Create(ctx, user); err != nil {
		return Account{}, fmt.Errorf("create user: %w", err)
	}

	return toAccount(user), nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (Session, error) {
	user, err := s.findForLogin(ctx, email)
	if err != nil {
		return Session{}, err
	}

	hash := s.dummyHash
	if user != nil {
		hash = user.PasswordHash
	}

	ok, err := s.hasher.Verify(ctx, password, hash)
	if err != nil {
		return Session{}, fmt.Errorf("verify password: %w", err)
	}

	if user == nil || !ok || user.Status != domain.UserActive {
		return Session{}, domain.ErrInvalidCredentials
	}

	tok, err := s.issuer.Issue(ctx, user.ID)
	if err != nil {
		return Session{}, fmt.Errorf("issue token: %w", err)
	}

	return Session{
		Token:     tok.Value,
		ExpiresAt: tok.ExpiresAt,
		UserID:    user.ID,
	}, nil
}

func (s *AuthService) findForLogin(ctx context.Context, rawEmail string) (*domain.User, error) {
	email, err := domain.NormalizeEmail(rawEmail)
	if err != nil {
		return nil, nil
	}

	user, err := s.users.GetByEmail(ctx, email)
	if errors.Is(err, domain.ErrUserNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}

	return &user, nil
}

func (s *AuthService) Logout(ctx context.Context, rawToken string) error {
	claims, err := s.verify(ctx, rawToken)
	if err != nil {
		return err
	}

	if err := s.blocklist.Block(ctx, claims.TokenID, claims.ExpiresAt); err != nil {
		return fmt.Errorf("block token: %w", err)
	}

	return nil
}

func (s *AuthService) Authenticate(ctx context.Context, rawToken string) (domain.UserID, error) {
	claims, err := s.verify(ctx, rawToken)
	if err != nil {
		return "", err
	}

	user, err := s.users.GetByID(ctx, claims.UserID)
	if errors.Is(err, domain.ErrUserNotFound) {
		return "", ErrUnauthenticated
	}
	if err != nil {
		return "", fmt.Errorf("get user: %w", err)
	}

	if user.Status != domain.UserActive {
		return "", ErrUnauthenticated
	}

	return user.ID, nil
}

func (s *AuthService) verify(ctx context.Context, rawToken string) (TokenClaims, error) {
	if err := ctx.Err(); err != nil {
		return TokenClaims{}, err
	}
	if rawToken == "" {
		return TokenClaims{}, ErrUnauthenticated
	}

	claims, err := s.verifier.Verify(ctx, rawToken)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return TokenClaims{}, ctxErr
		}
		return TokenClaims{}, ErrUnauthenticated
	}

	blocked, err := s.blocklist.IsBlocked(ctx, claims.TokenID)
	if err != nil {
		return TokenClaims{}, fmt.Errorf("check blocklist: %w", err)
	}
	if blocked {
		return TokenClaims{}, ErrUnauthenticated
	}

	return claims, nil
}

func validateSignUp(in SignUpInput) (string, string, error) {
	email, fullName, err := domain.ValidateSignUp(in.Email, in.FullName)

	var fields []domain.FieldError
	var ve *domain.ValidationError
	if errors.As(err, &ve) {
		fields = append(fields, ve.Fields...)
	} else if err != nil {
		return "", "", err
	}

	if n := len(in.Password); n < security.MinPasswordBytes || n > security.MaxPasswordBytes {
		fields = append(fields, domain.FieldError{Field: "password", Reason: "must be 8 to 72 bytes"})
	}

	if len(fields) > 0 {
		return "", "", &domain.ValidationError{Fields: fields}
	}

	return email, fullName, nil
}
