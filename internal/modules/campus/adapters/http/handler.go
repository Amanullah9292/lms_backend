package httpadapter

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	openapi "github.com/mac/fuuast_lms/internal/modules/campus/adapters/http/generated"
	"github.com/mac/fuuast_lms/internal/modules/campus/application"
	"github.com/mac/fuuast_lms/internal/modules/campus/domain"
)

type Handler struct {
	useCases application.CampusUseCases
}

func NewHandler(useCases application.CampusUseCases) *Handler {
	return &Handler{useCases: useCases}
}

var _ openapi.ServerInterface = (*Handler)(nil)

// Request DTOs are HTTP-specific.
// Password is accepted only in the create request.
type createCampusRequest struct {
	Campus struct {
		Code     string          `json:"code"`
		Name     string          `json:"name"`
		Location domain.Location `json:"location"`
		Area     domain.Area     `json:"area"`
		Contact  domain.Contact  `json:"contact"`
	} `json:"campus"`

	Administrator struct {
		Name     string `json:"name"`
		AdminID  string `json:"adminId"`
		Password string `json:"password"`
	} `json:"administrator"`
}

type updateCampusRequest struct {
	Name     *string               `json:"name"`
	Location *domain.Location      `json:"location"`
	Area     *domain.Area          `json:"area"`
	Contact  *updateContactRequest `json:"contact"`
}

// updateContactRequest allows changing email or phone independently.
// An omitted field is left unchanged; "" clears it.
type updateContactRequest struct {
	Email *string `json:"email"`
	Phone *string `json:"phone"`
}

type campusListResponse struct {
	Items    []domain.CampusRecord `json:"items"`
	Total    int                   `json:"total"`
	Page     int                   `json:"page"`
	PageSize int                   `json:"pageSize"`
}

// POST /api/v1/campuses
func (h *Handler) CreateCampus(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request createCampusRequest

	if err := decodeJSON(w, r, &request); err != nil {
		writeDecodeError(w, err)
		return
	}

	record, err := h.useCases.Create(
		r.Context(),
		application.CreateCampusInput{
			Code:     request.Campus.Code,
			Name:     request.Campus.Name,
			Location: request.Campus.Location,
			Area:     request.Campus.Area,
			Contact:  request.Campus.Contact,

			AdministratorName:     request.Administrator.Name,
			AdministratorID:       request.Administrator.AdminID,
			AdministratorPassword: request.Administrator.Password,
		},
	)
	if err != nil {
		writeApplicationError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, record)
}

// GET /api/v1/campuses
func (h *Handler) ListCampuses(
	w http.ResponseWriter,
	r *http.Request,
	_ openapi.ListCampusesParams,
) {
	page, err := queryInt(r, "page", 1)
	if err != nil || page < 1 {
		writeError(w, http.StatusBadRequest, "INVALID_PAGE", "page must be a positive integer")
		return
	}

	pageSize, err := queryInt(r, "pageSize", 20)
	if err != nil || pageSize < 1 || pageSize > 100 {
		writeError(w, http.StatusBadRequest, "INVALID_PAGE_SIZE", "pageSize must be between 1 and 100")
		return
	}

	result, err := h.useCases.List(r.Context(), page, pageSize)
	if err != nil {
		writeApplicationError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, campusListResponse{
		Items:    result.Items,
		Total:    result.Total,
		Page:     result.Page,
		PageSize: result.PageSize,
	})
}

// GET /api/v1/campuses/{campusID}
func (h *Handler) GetCampus(
	w http.ResponseWriter,
	r *http.Request,
	campusID string,
) {
	record, err := h.useCases.GetByID(r.Context(), campusID)
	if err != nil {
		writeApplicationError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, record)
}

// PATCH /api/v1/campuses/{campusID}
func (h *Handler) UpdateCampus(
	w http.ResponseWriter,
	r *http.Request,
	campusID string,
) {
	var request updateCampusRequest

	if err := decodeJSON(w, r, &request); err != nil {
		writeDecodeError(w, err)
		return
	}

	update := domain.CampusUpdate{
		Name:     request.Name,
		Location: request.Location,
		Area:     request.Area,
	}

	if request.Contact != nil {
		update.Contact = &domain.ContactUpdate{
			Email: request.Contact.Email,
			Phone: request.Contact.Phone,
		}
	}

	record, err := h.useCases.Update(r.Context(), campusID, update)
	if err != nil {
		writeApplicationError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, record)
}

func queryInt(r *http.Request, key string, fallback int) (int, error) {
	value := strings.TrimSpace(r.URL.Query().Get(key))

	if value == "" {
		return fallback, nil
	}

	return strconv.Atoi(value)
}

func decodeJSON(
	w http.ResponseWriter,
	r *http.Request,
	destination any,
) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(destination); err != nil {
		return fmt.Errorf("decode JSON body: %w", err)
	}

	// RawMessage accepts any value, so a second JSON value is detected
	// here instead of being reported as an unknown field.
	if err := decoder.Decode(&json.RawMessage{}); err != io.EOF {
		if err == nil {
			return errMultipleJSONValues
		}

		return fmt.Errorf("decode trailing data: %w", err)
	}

	return nil
}

var errMultipleJSONValues = errors.New("request body contains more than one JSON value")

// writeDecodeError maps known body-decoding failures to general client
// messages without exposing decoder internals. Anything unrecognised is
// logged and reported as an internal error.
func writeDecodeError(w http.ResponseWriter, err error) {
	var (
		syntaxError    *json.SyntaxError
		typeError      *json.UnmarshalTypeError
		maxBytesError  *http.MaxBytesError
		invalidRequest = http.StatusBadRequest
	)

	switch {
	case errors.As(err, &maxBytesError):
		writeError(w, invalidRequest, "REQUEST_TOO_LARGE", "Request body is too large")

	case errors.Is(err, io.EOF):
		writeError(w, invalidRequest, "EMPTY_BODY", "Request body is required")

	case errors.As(err, &syntaxError), errors.Is(err, io.ErrUnexpectedEOF):
		writeError(w, invalidRequest, "MALFORMED_JSON", "Request body is not valid JSON")

	case errors.As(err, &typeError):
		writeError(w, invalidRequest, "INVALID_FIELD_TYPE", "A field in the request body has an invalid type")

	case strings.Contains(err.Error(), "json: unknown field "):
		// encoding/json has no typed error for unknown fields.
		writeError(w, invalidRequest, "UNKNOWN_FIELD", "Request body contains an unknown field")

	case errors.Is(err, errMultipleJSONValues):
		writeError(w, invalidRequest, "MULTIPLE_JSON_VALUES", "Request body must contain a single JSON object")

	default:
		log.Printf("request body decoding failed: %v", err)
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "An internal error occurred")
	}
}

func writeJSON(
	w http.ResponseWriter,
	status int,
	value any,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("response encoding failed: %v", err)
	}
}

func writeError(
	w http.ResponseWriter,
	status int,
	code string,
	message string,
) {
	writeJSON(w, status, map[string]string{
		"code":    code,
		"message": message,
	})
}

func writeApplicationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, "CAMPUS_NOT_FOUND", "Campus not found")

	case errors.Is(err, domain.ErrCampusCodeConflict):
		writeError(w, http.StatusConflict, "CAMPUS_CODE_EXISTS", "Campus code already exists")

	case errors.Is(err, domain.ErrAdminIDConflict):
		writeError(w, http.StatusConflict, "ADMIN_ID_EXISTS", "Administrator ID already exists")

	case errors.Is(err, domain.ErrInvalidCampus):
		writeError(w, http.StatusBadRequest, "INVALID_CAMPUS", "Campus information is invalid")

	case errors.Is(err, domain.ErrInvalidAdmin):
		writeError(w, http.StatusBadRequest, "INVALID_ADMINISTRATOR", "Administrator information is invalid")

	case errors.Is(err, domain.ErrInvalidID):
		writeError(w, http.StatusBadRequest, "INVALID_CAMPUS_ID", "Campus ID is invalid")

	default:
		log.Printf("campus operation failed: %v", err)
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "An internal error occurred")
	}
}
