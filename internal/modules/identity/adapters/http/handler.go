// Package httpadapter is the HTTP adapter of the identity module.
package httpadapter

import (
	"context"
	"errors"
	"net/http"

	openapi "github.com/mac/fuuast_lms/internal/modules/identity/adapters/http/generated"
	"github.com/mac/fuuast_lms/internal/modules/identity/application"
	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
	"github.com/mac/fuuast_lms/internal/platform/authctx"
	"github.com/mac/fuuast_lms/internal/platform/httpx"
)

// Handler implements the generated strict server. JSON decoding, request
// validation and auth happen before it is called; it only maps between
// HTTP types and the identity use cases.
type Handler struct {
	auth    application.AuthUseCases
	profile application.ProfileUseCases
}

func NewHandler(auth application.AuthUseCases, profile application.ProfileUseCases) *Handler {
	return &Handler{auth: auth, profile: profile}
}

var _ openapi.StrictServerInterface = (*Handler)(nil)

// POST /api/v1/auth/signup
func (h *Handler) SignUp(
	ctx context.Context,
	request openapi.SignUpRequestObject,
) (openapi.SignUpResponseObject, error) {
	if request.Body == nil {
		return emptyBody(), nil
	}

	account, err := h.auth.SignUp(ctx, application.SignUpInput{
		Email:    request.Body.Email,
		Password: request.Body.Password,
		FullName: request.Body.FullName,
	})
	if err != nil {
		return applicationError(err)
	}

	return openapi.SignUp201JSONResponse(toAccount(account)), nil
}

// POST /api/v1/auth/login
func (h *Handler) Login(
	ctx context.Context,
	request openapi.LoginRequestObject,
) (openapi.LoginResponseObject, error) {
	if request.Body == nil {
		return emptyBody(), nil
	}

	session, err := h.auth.Login(ctx, request.Body.Email, request.Body.Password)
	if err != nil {
		return applicationError(err)
	}

	return openapi.Login200JSONResponse{
		AccessToken: session.Token,
		ExpiresAt:   session.ExpiresAt,
	}, nil
}

// POST /api/v1/auth/logout
func (h *Handler) Logout(
	ctx context.Context,
	_ openapi.LogoutRequestObject,
) (openapi.LogoutResponseObject, error) {
	// The guard stores the token of an authenticated request.
	raw, ok := authctx.TokenFrom(ctx)
	if !ok {
		return unauthenticated(), nil
	}

	if err := h.auth.Logout(ctx, raw); err != nil {
		return applicationError(err)
	}

	return openapi.Logout204Response{}, nil
}

// GET /api/v1/me
func (h *Handler) GetMe(
	ctx context.Context,
	_ openapi.GetMeRequestObject,
) (openapi.GetMeResponseObject, error) {
	id, ok := callerID(ctx)
	if !ok {
		return unauthenticated(), nil
	}

	me, err := h.profile.GetMe(ctx, id)
	if err != nil {
		return applicationError(err)
	}

	return openapi.GetMe200JSONResponse(toMe(me)), nil
}

// PATCH /api/v1/me/profile
func (h *Handler) UpdateMyProfile(
	ctx context.Context,
	request openapi.UpdateMyProfileRequestObject,
) (openapi.UpdateMyProfileResponseObject, error) {
	if request.Body == nil {
		return emptyBody(), nil
	}

	id, ok := callerID(ctx)
	if !ok {
		return unauthenticated(), nil
	}

	profile, err := h.profile.UpdateProfile(ctx, id, toProfileUpdate(*request.Body))
	if err != nil {
		return applicationError(err)
	}

	return openapi.UpdateMyProfile200JSONResponse(toProfile(profile)), nil
}

// GET /api/v1/me/qualifications
func (h *Handler) ListMyQualifications(
	ctx context.Context,
	_ openapi.ListMyQualificationsRequestObject,
) (openapi.ListMyQualificationsResponseObject, error) {
	id, ok := callerID(ctx)
	if !ok {
		return unauthenticated(), nil
	}

	list, err := h.profile.ListQualifications(ctx, id)
	if err != nil {
		return applicationError(err)
	}

	return openapi.ListMyQualifications200JSONResponse{Items: toQualifications(list)}, nil
}

// POST /api/v1/me/qualifications
func (h *Handler) AddMyQualification(
	ctx context.Context,
	request openapi.AddMyQualificationRequestObject,
) (openapi.AddMyQualificationResponseObject, error) {
	if request.Body == nil {
		return emptyBody(), nil
	}

	id, ok := callerID(ctx)
	if !ok {
		return unauthenticated(), nil
	}

	q, err := h.profile.AddQualification(ctx, id, toQualificationInput(*request.Body))
	if err != nil {
		return applicationError(err)
	}

	return openapi.AddMyQualification201JSONResponse(toQualification(q)), nil
}

// PUT /api/v1/me/qualifications/{qualificationId}
func (h *Handler) ReplaceMyQualification(
	ctx context.Context,
	request openapi.ReplaceMyQualificationRequestObject,
) (openapi.ReplaceMyQualificationResponseObject, error) {
	if request.Body == nil {
		return emptyBody(), nil
	}

	id, ok := callerID(ctx)
	if !ok {
		return unauthenticated(), nil
	}

	q, err := h.profile.UpdateQualification(
		ctx,
		id,
		request.QualificationId.String(),
		toQualificationInput(*request.Body),
	)
	if err != nil {
		return applicationError(err)
	}

	return openapi.ReplaceMyQualification200JSONResponse(toQualification(q)), nil
}

// DELETE /api/v1/me/qualifications/{qualificationId}
func (h *Handler) DeleteMyQualification(
	ctx context.Context,
	request openapi.DeleteMyQualificationRequestObject,
) (openapi.DeleteMyQualificationResponseObject, error) {
	id, ok := callerID(ctx)
	if !ok {
		return unauthenticated(), nil
	}

	if err := h.profile.DeleteQualification(ctx, id, request.QualificationId.String()); err != nil {
		return applicationError(err)
	}

	return openapi.DeleteMyQualification204Response{}, nil
}

// callerID reads the caller stored by the guard. ok is false when the
// guard is not wired; the request is then refused with 401.
func callerID(ctx context.Context) (domain.UserID, bool) {
	p, ok := authctx.PrincipalFrom(ctx)
	if !ok || p.UserID == "" {
		return "", false
	}

	return domain.UserID(p.UserID), true
}

// errorResponse is one error type for every operation, written with the
// shared httpx error body. Each status used here is listed in the spec.
type errorResponse struct {
	status  int
	code    string
	message string
	fields  []httpx.FieldError
}

func (e errorResponse) visit(w http.ResponseWriter) error {
	if e.status == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}

	httpx.WriteError(w, e.status, e.code, e.message, e.fields)
	return nil
}

func (e errorResponse) VisitSignUpResponse(w http.ResponseWriter) error { return e.visit(w) }
func (e errorResponse) VisitLoginResponse(w http.ResponseWriter) error  { return e.visit(w) }
func (e errorResponse) VisitLogoutResponse(w http.ResponseWriter) error { return e.visit(w) }
func (e errorResponse) VisitGetMeResponse(w http.ResponseWriter) error  { return e.visit(w) }

func (e errorResponse) VisitUpdateMyProfileResponse(w http.ResponseWriter) error {
	return e.visit(w)
}

func (e errorResponse) VisitListMyQualificationsResponse(w http.ResponseWriter) error {
	return e.visit(w)
}

func (e errorResponse) VisitAddMyQualificationResponse(w http.ResponseWriter) error {
	return e.visit(w)
}

func (e errorResponse) VisitReplaceMyQualificationResponse(w http.ResponseWriter) error {
	return e.visit(w)
}

func (e errorResponse) VisitDeleteMyQualificationResponse(w http.ResponseWriter) error {
	return e.visit(w)
}

func emptyBody() errorResponse {
	return errorResponse{
		status:  http.StatusBadRequest,
		code:    httpx.CodeEmptyBody,
		message: "Request body is required",
	}
}

func unauthenticated() errorResponse {
	return errorResponse{
		status:  http.StatusUnauthorized,
		code:    httpx.CodeUnauthenticated,
		message: "Authentication is required",
	}
}

// applicationError maps known use-case errors to responses. Unknown
// errors are returned as errors, so the strict server's response error
// handler logs them and answers 500 without details.
func applicationError(err error) (errorResponse, error) {
	var validation *domain.ValidationError

	switch {
	case errors.As(err, &validation):
		return errorResponse{
			status:  http.StatusBadRequest,
			code:    httpx.CodeValidationFailed,
			message: "Request validation failed",
			fields:  toFieldErrors(validation.Fields),
		}, nil

	case errors.Is(err, domain.ErrEmailTaken):
		return errorResponse{status: http.StatusConflict, code: "EMAIL_TAKEN", message: "Email is already registered"}, nil

	case errors.Is(err, domain.ErrInvalidCredentials):
		return errorResponse{status: http.StatusUnauthorized, code: "INVALID_CREDENTIALS", message: "Email or password is wrong"}, nil

	// A user deleted or disabled after the guard ran is treated like a
	// bad token.
	case errors.Is(err, application.ErrUnauthenticated), errors.Is(err, domain.ErrUserNotFound):
		return unauthenticated(), nil

	case errors.Is(err, domain.ErrQualificationNotFound):
		return errorResponse{status: http.StatusNotFound, code: "QUALIFICATION_NOT_FOUND", message: "Qualification not found"}, nil

	default:
		return errorResponse{}, err
	}
}
