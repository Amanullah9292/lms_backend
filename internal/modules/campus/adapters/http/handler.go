package httpadapter

import (
	"context"
	"errors"
	"net/http"

	openapi "github.com/mac/fuuast_lms/internal/modules/campus/adapters/http/generated"
	"github.com/mac/fuuast_lms/internal/modules/campus/application"
	"github.com/mac/fuuast_lms/internal/modules/campus/domain"
	"github.com/mac/fuuast_lms/internal/platform/authctx"
	"github.com/mac/fuuast_lms/internal/platform/httpx"
)

// Handler implements the generated strict server. JSON decoding, request
// validation, auth and role checks happen before it is called; it only
// maps between HTTP types and the campus use cases.
type Handler struct {
	useCases application.CampusUseCases
}

func NewHandler(useCases application.CampusUseCases) *Handler {
	return &Handler{useCases: useCases}
}

var _ openapi.StrictServerInterface = (*Handler)(nil)

// Defaults for list paging. The validator enforces the limits; it does
// not fill in defaults.
const (
	defaultPage     = 1
	defaultPageSize = 20
)

// GET /api/v1/campuses
func (h *Handler) ListCampuses(
	ctx context.Context,
	request openapi.ListCampusesRequestObject,
) (openapi.ListCampusesResponseObject, error) {
	page, pageSize := defaultPage, defaultPageSize

	if request.Params.Page != nil {
		page = *request.Params.Page
	}

	if request.Params.PageSize != nil {
		pageSize = *request.Params.PageSize
	}

	result, err := h.useCases.List(ctx, page, pageSize)
	if err != nil {
		return applicationError(err)
	}

	body, err := toListResponse(result)
	if err != nil {
		return nil, err
	}

	return openapi.ListCampuses200JSONResponse(body), nil
}

// POST /api/v1/campuses
func (h *Handler) CreateCampus(
	ctx context.Context,
	request openapi.CreateCampusRequestObject,
) (openapi.CreateCampusResponseObject, error) {
	if request.Body == nil {
		return emptyBody(), nil
	}

	record, err := h.useCases.Create(ctx, toCreateInput(*request.Body))
	if err != nil {
		return applicationError(err)
	}

	body, err := toRecord(record)
	if err != nil {
		return nil, err
	}

	return openapi.CreateCampus201JSONResponse(body), nil
}

// GET /api/v1/campuses/{campusCode}
func (h *Handler) GetCampus(
	ctx context.Context,
	request openapi.GetCampusRequestObject,
) (openapi.GetCampusResponseObject, error) {
	record, err := h.useCases.GetByCode(ctx, request.CampusCode)
	if err != nil {
		return applicationError(err)
	}

	body, err := toRecord(record)
	if err != nil {
		return nil, err
	}

	return openapi.GetCampus200JSONResponse(body), nil
}

// PATCH /api/v1/campuses/{campusCode}
func (h *Handler) UpdateCampus(
	ctx context.Context,
	request openapi.UpdateCampusRequestObject,
) (openapi.UpdateCampusResponseObject, error) {
	if request.Body == nil {
		return emptyBody(), nil
	}

	// The guard has already authenticated the caller. A missing principal
	// means the guard is not wired, so the request is refused.
	actor, ok := authctx.PrincipalFrom(ctx)
	if !ok {
		return errorResponse{
			status:  http.StatusUnauthorized,
			code:    httpx.CodeUnauthenticated,
			message: "Authentication is required",
		}, nil
	}

	record, err := h.useCases.Update(
		ctx,
		actor,
		request.CampusCode,
		toCampusUpdate(*request.Body),
	)
	if err != nil {
		return applicationError(err)
	}

	body, err := toRecord(record)
	if err != nil {
		return nil, err
	}

	return openapi.UpdateCampus200JSONResponse(body), nil
}

// DELETE /api/v1/campuses/{campusCode}
func (h *Handler) DeactivateCampus(
	ctx context.Context,
	request openapi.DeactivateCampusRequestObject,
) (openapi.DeactivateCampusResponseObject, error) {
	if _, err := h.useCases.Deactivate(ctx, request.CampusCode); err != nil {
		return applicationError(err)
	}

	return openapi.DeactivateCampus204Response{}, nil
}

// POST /api/v1/campuses/{campusCode}/activate
func (h *Handler) ActivateCampus(
	ctx context.Context,
	request openapi.ActivateCampusRequestObject,
) (openapi.ActivateCampusResponseObject, error) {
	record, err := h.useCases.Activate(ctx, request.CampusCode)
	if err != nil {
		return applicationError(err)
	}

	body, err := toRecord(record)
	if err != nil {
		return nil, err
	}

	return openapi.ActivateCampus200JSONResponse(body), nil
}

// errorResponse is one error type for every operation, written with the
// shared httpx error body. Each status used here is listed in the spec.
type errorResponse struct {
	status  int
	code    string
	message string
}

func (e errorResponse) visit(w http.ResponseWriter) error {
	if e.status == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}

	httpx.WriteError(w, e.status, e.code, e.message, nil)
	return nil
}

func (e errorResponse) VisitListCampusesResponse(w http.ResponseWriter) error {
	return e.visit(w)
}

func (e errorResponse) VisitCreateCampusResponse(w http.ResponseWriter) error {
	return e.visit(w)
}

func (e errorResponse) VisitGetCampusResponse(w http.ResponseWriter) error {
	return e.visit(w)
}

func (e errorResponse) VisitUpdateCampusResponse(w http.ResponseWriter) error {
	return e.visit(w)
}

func (e errorResponse) VisitDeactivateCampusResponse(w http.ResponseWriter) error {
	return e.visit(w)
}

func (e errorResponse) VisitActivateCampusResponse(w http.ResponseWriter) error {
	return e.visit(w)
}

func emptyBody() errorResponse {
	return errorResponse{
		status:  http.StatusBadRequest,
		code:    httpx.CodeEmptyBody,
		message: "Request body is required",
	}
}

// applicationError maps known use-case errors to responses. Unknown
// errors are returned as errors, so the strict server's response error
// handler logs them and answers 500 without details.
func applicationError(err error) (errorResponse, error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return errorResponse{http.StatusNotFound, "CAMPUS_NOT_FOUND", "Campus not found"}, nil

	case errors.Is(err, domain.ErrCampusCodeConflict):
		return errorResponse{http.StatusConflict, "CAMPUS_CODE_EXISTS", "Campus code already exists"}, nil

	case errors.Is(err, domain.ErrAdminIDConflict):
		return errorResponse{http.StatusConflict, "ADMIN_ID_EXISTS", "Administrator ID already exists"}, nil

	case errors.Is(err, domain.ErrCampusInactive):
		return errorResponse{http.StatusConflict, "CAMPUS_INACTIVE", "Campus is inactive"}, nil

	case errors.Is(err, application.ErrForbidden):
		return errorResponse{http.StatusForbidden, httpx.CodeForbidden, "You may not change this campus"}, nil

	case errors.Is(err, domain.ErrInvalidCampus):
		return errorResponse{http.StatusBadRequest, "INVALID_CAMPUS", "Campus information is invalid"}, nil

	case errors.Is(err, domain.ErrInvalidAdmin):
		return errorResponse{http.StatusBadRequest, "INVALID_ADMINISTRATOR", "Administrator information is invalid"}, nil

	case errors.Is(err, domain.ErrInvalidID):
		return errorResponse{http.StatusBadRequest, "INVALID_CAMPUS_CODE", "Campus code is invalid"}, nil

	default:
		return errorResponse{}, err
	}
}
