package httpadapter

import (
	"fmt"

	"github.com/google/uuid"

	openapi "github.com/mac/fuuast_lms/internal/modules/campus/adapters/http/generated"
	"github.com/mac/fuuast_lms/internal/modules/campus/application"
	"github.com/mac/fuuast_lms/internal/modules/campus/domain"
)

// Request mapping: generated types → use-case inputs.

func toCreateInput(body openapi.CreateCampusRequest) application.CreateCampusInput {
	input := application.CreateCampusInput{
		Code:     body.Campus.Code,
		Name:     body.Campus.Name,
		Location: toLocation(body.Campus.Location),
		Area:     toArea(body.Campus.Area),

		AdministratorName: body.Administrator.Name,
		AdministratorID:   body.Administrator.AdminId,
	}

	if body.Campus.Contact != nil {
		input.Contact = domain.Contact{
			Email: deref(body.Campus.Contact.Email),
			Phone: deref(body.Campus.Contact.Phone),
		}
	}

	// The password is required by the spec; it is a pointer only because
	// it is writeOnly. A missing value fails the service length check.
	input.AdministratorPassword = deref(body.Administrator.Password)

	return input
}

func toCampusUpdate(body openapi.UpdateCampusRequest) domain.CampusUpdate {
	update := domain.CampusUpdate{Name: body.Name}

	if body.Location != nil {
		location := toLocation(*body.Location)
		update.Location = &location
	}

	if body.Area != nil {
		area := toArea(*body.Area)
		update.Area = &area
	}

	// Omitted fields stay nil (unchanged); "" clears a value.
	if body.Contact != nil {
		update.Contact = &domain.ContactUpdate{
			Email: body.Contact.Email,
			Phone: body.Contact.Phone,
		}
	}

	return update
}

func toLocation(l openapi.CampusLocation) domain.Location {
	return domain.Location{
		Address:    l.Address,
		City:       l.City,
		Region:     l.Region,
		Country:    l.Country,
		PostalCode: deref(l.PostalCode),
	}
}

func toArea(a openapi.CampusArea) domain.Area {
	return domain.Area{Value: a.Value, Unit: domain.AreaUnit(a.Unit)}
}

// Response mapping: domain → generated types. The administrator's
// password hash has no field in the response type, so it cannot leak.

func toRecord(r domain.CampusRecord) (openapi.CampusRecord, error) {
	c := r.Campus
	a := r.Administrator

	adminID, err := uuid.Parse(a.ID)
	if err != nil {
		return openapi.CampusRecord{}, fmt.Errorf("campus %s: administrator id: %w", c.Code, err)
	}

	location := openapi.CampusLocation{
		Address:    c.Location.Address,
		City:       c.Location.City,
		Region:     c.Location.Region,
		Country:    c.Location.Country,
		PostalCode: optional(c.Location.PostalCode),
	}

	record := openapi.CampusRecord{
		Campus: openapi.Campus{
			Code:     c.Code,
			Name:     c.Name,
			Status:   openapi.CampusStatus(c.Status),
			Location: location,
			Area: openapi.CampusArea{
				Value: c.Area.Value,
				Unit:  openapi.CampusAreaUnit(c.Area.Unit),
			},
			Contact: openapi.CampusContact{
				Email: optional(c.Contact.Email),
				Phone: optional(c.Contact.Phone),
			},
			CreatedAt: c.CreatedAt,
			UpdatedAt: c.UpdatedAt,
		},
		Administrator: openapi.CampusAdministrator{
			Id:         adminID,
			CampusCode: a.CampusCode,
			Name:       a.Name,
			AdminId:    a.AdminID,
			CreatedAt:  a.CreatedAt,
		},
	}

	return record, nil
}

func toListResponse(p application.CampusPage) (openapi.CampusListResponse, error) {
	items := make([]openapi.CampusRecord, 0, len(p.Items))
	for _, r := range p.Items {
		item, err := toRecord(r)
		if err != nil {
			return openapi.CampusListResponse{}, err
		}
		items = append(items, item)
	}

	return openapi.CampusListResponse{
		Items:    items,
		Total:    p.Total,
		Page:     p.Page,
		PageSize: p.PageSize,
	}, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// optional turns "" into an omitted JSON field.
func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
