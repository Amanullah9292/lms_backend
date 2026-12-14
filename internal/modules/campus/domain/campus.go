package domain

import (
	"errors"
	"math"
	"net/mail"
	"regexp"
	"strings"
	"time"
)

var (
	ErrNotFound           = errors.New("campus not found")
	ErrCampusCodeConflict = errors.New("campus code already exists")
	ErrAdminIDConflict    = errors.New("administrator ID already exists")
	ErrInvalidCampus      = errors.New("invalid campus information")
	ErrInvalidAdmin       = errors.New("invalid administrator information")
	ErrInvalidID          = errors.New("invalid campus code")
	ErrCampusInactive     = errors.New("campus is inactive")
)

// Status is the campus lifecycle state. Deactivating a campus keeps all
// of its details so it can be activated again later.
type Status string

const (
	StatusActive   Status = "active"
	StatusInactive Status = "inactive"
)

type AreaUnit string

const (
	Acres        AreaUnit = "acres"
	Hectares     AreaUnit = "hectares"
	SquareMeters AreaUnit = "square_meters"
)

type Area struct {
	Value float64  `json:"value"`
	Unit  AreaUnit `json:"unit"`
}

type Location struct {
	Address    string `json:"address"`
	City       string `json:"city"`
	Region     string `json:"region"`
	Country    string `json:"country"`
	PostalCode string `json:"postalCode,omitempty"`
}

type Contact struct {
	Email string `json:"email,omitempty"`
	Phone string `json:"phone,omitempty"`
}

// Campus is identified by its code (for example PBK001). The code is
// unique and never changes, even when the campus is renamed.
type Campus struct {
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Status    Status    `json:"status"`
	Location  Location  `json:"location"`
	Area      Area      `json:"area"`
	Contact   Contact   `json:"contact"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// PasswordHash is internal and must never be returned through HTTP.
type CampusAdministrator struct {
	ID           string    `json:"id"`
	CampusCode   string    `json:"campusCode"`
	Name         string    `json:"name"`
	AdminID      string    `json:"adminId"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"createdAt"`
}

type CampusRecord struct {
	Campus        Campus              `json:"campus"`
	Administrator CampusAdministrator `json:"administrator"`
}

type CampusUpdate struct {
	Name     *string
	Location *Location
	Area     *Area
	Contact  *ContactUpdate
}

// ContactUpdate is a partial contact change.
// A nil field is left unchanged; a non-nil empty string clears it.
type ContactUpdate struct {
	Email *string
	Phone *string
}

// Campus codes are three capital letters followed by three digits.
// Lowercase input is rejected, not converted.
var campusCodePattern = regexp.MustCompile(`^[A-Z]{3}[0-9]{3}$`)

var adminIDPattern = regexp.MustCompile(
	`^[A-Za-z0-9][A-Za-z0-9._@+-]{1,126}[A-Za-z0-9]$`,
)

// ValidateCode reports ErrInvalidID when code is not a campus code.
func ValidateCode(code string) error {
	if !campusCodePattern.MatchString(code) {
		return ErrInvalidID
	}

	return nil
}

func NormalizeAndValidateCampus(c Campus) (Campus, error) {
	c.Name = strings.TrimSpace(c.Name)

	if !campusCodePattern.MatchString(c.Code) {
		return c, ErrInvalidCampus
	}

	if len([]rune(c.Name)) < 2 || len([]rune(c.Name)) > 120 {
		return c, ErrInvalidCampus
	}

	location, err := ValidateLocation(c.Location)
	if err != nil {
		return c, err
	}

	area, err := ValidateArea(c.Area)
	if err != nil {
		return c, err
	}

	contact, err := ValidateContact(c.Contact)
	if err != nil {
		return c, err
	}

	c.Location = location
	c.Area = area
	c.Contact = contact

	return c, nil
}

func NormalizeAndValidateAdministrator(
	name string,
	adminID string,
) (string, string, error) {
	name = strings.TrimSpace(name)
	adminID = strings.ToLower(strings.TrimSpace(adminID))

	if len([]rune(name)) < 2 || len([]rune(name)) > 120 {
		return "", "", ErrInvalidAdmin
	}

	if len(adminID) < 3 ||
		len(adminID) > 128 ||
		!adminIDPattern.MatchString(adminID) {
		return "", "", ErrInvalidAdmin
	}

	return name, adminID, nil
}

func ValidateLocation(location Location) (Location, error) {
	location.Address = strings.TrimSpace(location.Address)
	location.City = strings.TrimSpace(location.City)
	location.Region = strings.TrimSpace(location.Region)
	location.Country = strings.TrimSpace(location.Country)
	location.PostalCode = strings.TrimSpace(location.PostalCode)

	if location.Address == "" || len(location.Address) > 255 ||
		location.City == "" || len(location.City) > 100 ||
		location.Region == "" || len(location.Region) > 100 ||
		location.Country == "" || len(location.Country) > 100 ||
		len(location.PostalCode) > 20 {
		return location, ErrInvalidCampus
	}

	return location, nil
}

func ValidateArea(area Area) (Area, error) {
	if math.IsNaN(area.Value) ||
		math.IsInf(area.Value, 0) ||
		area.Value <= 0 {
		return area, ErrInvalidCampus
	}

	switch area.Unit {
	case Acres, Hectares, SquareMeters:
		return area, nil
	default:
		return area, ErrInvalidCampus
	}
}

func ValidateContact(contact Contact) (Contact, error) {
	contact.Email = strings.TrimSpace(contact.Email)
	contact.Phone = strings.TrimSpace(contact.Phone)

	if contact.Email != "" {
		address, err := mail.ParseAddress(contact.Email)
		if err != nil || address.Address != contact.Email {
			return contact, ErrInvalidCampus
		}
	}

	if contact.Phone != "" &&
		(len(contact.Phone) < 5 || len(contact.Phone) > 32) {
		return contact, ErrInvalidCampus
	}

	return contact, nil
}

func ValidateUpdate(update CampusUpdate) (CampusUpdate, error) {
	if update.Name == nil &&
		update.Location == nil &&
		update.Area == nil &&
		update.Contact == nil {
		return update, ErrInvalidCampus
	}

	if update.Name != nil {
		name := strings.TrimSpace(*update.Name)
		if len([]rune(name)) < 2 || len([]rune(name)) > 120 {
			return update, ErrInvalidCampus
		}
		update.Name = &name
	}

	if update.Location != nil {
		location, err := ValidateLocation(*update.Location)
		if err != nil {
			return update, err
		}
		update.Location = &location
	}

	if update.Area != nil {
		area, err := ValidateArea(*update.Area)
		if err != nil {
			return update, err
		}
		update.Area = &area
	}

	if update.Contact != nil {
		contact, err := ValidateContactUpdate(*update.Contact)
		if err != nil {
			return update, err
		}
		update.Contact = &contact
	}

	return update, nil
}

// ValidateContactUpdate validates only the contact fields that were supplied.
// At least one field must be supplied.
func ValidateContactUpdate(update ContactUpdate) (ContactUpdate, error) {
	if update.Email == nil && update.Phone == nil {
		return update, ErrInvalidCampus
	}

	var contact Contact

	if update.Email != nil {
		contact.Email = *update.Email
	}

	if update.Phone != nil {
		contact.Phone = *update.Phone
	}

	contact, err := ValidateContact(contact)
	if err != nil {
		return update, err
	}

	if update.Email != nil {
		update.Email = &contact.Email
	}

	if update.Phone != nil {
		update.Phone = &contact.Phone
	}

	return update, nil
}
