package domain

import (
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

type UserID string

type UserStatus string

const (
	UserActive   UserStatus = "active"
	UserDisabled UserStatus = "disabled"
)

const (
	GenderMale   = "male"
	GenderFemale = "female"
	GenderOther  = "other"
)

const (
	MinApplicantAge = 14
	maxEmailBytes   = 254
	minNameRunes    = 2
	maxNameRunes    = 120
	minAddressRunes = 5
	maxAddressRunes = 255
)

var (
	cnicDashed = regexp.MustCompile(`^\d{5}-\d{7}-\d$`)
	cnicPlain  = regexp.MustCompile(`^\d{13}$`)
	phoneValid = regexp.MustCompile(`^\+?\d{10,15}$`)
)

// User represents a single account with merged profile attributes.
// Optional profile fields default to empty/nil and can be updated later.
type User struct {
	ID           UserID
	Email        string
	PasswordHash string
	Status       UserStatus
	Verified     bool
	FullName     string
	FatherName   string
	CNIC         string
	DateOfBirth  *time.Time
	Gender       string
	Phone        string
	Address      string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Profile is a view/slice of a User's personal attributes.
type Profile struct {
	UserID      UserID
	FullName    string
	FatherName  string
	CNIC        string
	DateOfBirth *time.Time
	Gender      string
	Phone       string
	Address     string
	UpdatedAt   time.Time
}

func (u User) Profile() Profile {
	var dob *time.Time
	if u.DateOfBirth != nil {
		d := *u.DateOfBirth
		dob = &d
	}
	return Profile{
		UserID:      u.ID,
		FullName:    u.FullName,
		FatherName:  u.FatherName,
		CNIC:        u.CNIC,
		DateOfBirth: dob,
		Gender:      u.Gender,
		Phone:       u.Phone,
		Address:     u.Address,
		UpdatedAt:   u.UpdatedAt,
	}
}

// ProfileUpdate holds partial profile edits.
// Non-nil pointers indicate fields requested for update; nil means untouched.
type ProfileUpdate struct {
	FullName    *string
	FatherName  *string
	CNIC        *string
	DateOfBirth *time.Time
	Gender      *string
	Phone       *string
	Address     *string
}

// ProfileUpdateRequest represents a pending profile update for a user
// who already holds a role assignment (deleted upon approval or rejection).
type ProfileUpdateRequest struct {
	ID          string
	UserID      UserID
	FullName    *string
	FatherName  *string
	CNIC        *string
	DateOfBirth *time.Time
	Gender      *string
	Phone       *string
	Address     *string
	RequestedAt time.Time
}

func NormalizeEmail(raw string) (string, error) {
	var fe fieldErrors
	email := normalizeEmail(raw, &fe)
	return email, fe.err()
}

func ValidateFullName(name string) (string, error) {
	var fe fieldErrors
	v := normalizeName("fullName", name, &fe)
	return v, fe.err()
}

func ValidateSignUp(email, fullName string) (string, string, error) {
	var fe fieldErrors
	normEmail := normalizeEmail(email, &fe)
	normName := normalizeName("fullName", fullName, &fe)
	return normEmail, normName, fe.err()
}

func ValidateProfileUpdate(u ProfileUpdate, now time.Time) (ProfileUpdate, error) {
	var fe fieldErrors

	if u.FullName == nil && u.FatherName == nil && u.CNIC == nil &&
		u.DateOfBirth == nil && u.Gender == nil && u.Phone == nil &&
		u.Address == nil {
		fe.add("profile", "at least one field is required")
		return u, fe.err()
	}

	if u.FullName != nil {
		v := normalizeName("fullName", *u.FullName, &fe)
		u.FullName = &v
	}

	if u.FatherName != nil {
		v := strings.TrimSpace(*u.FatherName)
		if v != "" {
			v = normalizeName("fatherName", v, &fe)
		}
		u.FatherName = &v
	}

	if u.CNIC != nil {
		v := normalizeCNIC(*u.CNIC, &fe)
		u.CNIC = &v
	}

	if u.DateOfBirth != nil {
		v := normalizeDOB(*u.DateOfBirth, now, &fe)
		u.DateOfBirth = &v
	}

	if u.Gender != nil {
		v := normalizeGender(*u.Gender, &fe)
		u.Gender = &v
	}

	if u.Phone != nil {
		v := normalizePhone(*u.Phone, &fe)
		u.Phone = &v
	}

	if u.Address != nil {
		v := normalizeAddress(*u.Address, &fe)
		u.Address = &v
	}

	return u, fe.err()
}

func (p Profile) Apply(u ProfileUpdate, at time.Time) Profile {
	if u.FullName != nil {
		p.FullName = *u.FullName
	}
	if u.FatherName != nil {
		p.FatherName = *u.FatherName
	}
	if u.CNIC != nil {
		p.CNIC = *u.CNIC
	}
	if u.DateOfBirth != nil {
		dob := *u.DateOfBirth
		p.DateOfBirth = &dob
	}
	if u.Gender != nil {
		p.Gender = *u.Gender
	}
	if u.Phone != nil {
		p.Phone = *u.Phone
	}
	if u.Address != nil {
		p.Address = *u.Address
	}
	p.UpdatedAt = at
	return p
}

func IsCompleteForApply(p Profile, qs []Qualification) bool {
	if p.CNIC == "" || p.DateOfBirth == nil || p.Gender == "" ||
		p.Phone == "" || p.Address == "" {
		return false
	}

	var matric, intermediate bool
	for _, q := range qs {
		switch q.Type.Level() {
		case LevelMatric:
			matric = true
		case LevelIntermediate:
			intermediate = true
		}
	}

	return matric && intermediate
}

func normalizeEmail(raw string, fe *fieldErrors) string {
	email := strings.ToLower(strings.TrimSpace(raw))
	if email == "" {
		fe.add("email", "is required")
		return email
	}
	if len(email) > maxEmailBytes {
		fe.add("email", "must be at most 254 characters")
		return email
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		fe.add("email", "must be a valid email address")
	}
	return email
}

func normalizeName(field, raw string, fe *fieldErrors) string {
	name := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(name)
	if n < minNameRunes || n > maxNameRunes {
		fe.add(field, "must be 2 to 120 characters")
	}
	return name
}

func normalizeCNIC(raw string, fe *fieldErrors) string {
	v := strings.TrimSpace(raw)
	if v == "" {
		return ""
	}
	switch {
	case cnicPlain.MatchString(v):
		return v
	case cnicDashed.MatchString(v):
		return strings.ReplaceAll(v, "-", "")
	default:
		fe.add("cnic", "must be 13 digits (e.g. 12345-1234567-1)")
		return v
	}
}

func normalizeDOB(t time.Time, now time.Time, fe *fieldErrors) time.Time {
	y, m, d := t.Date()
	dob := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)

	ny, nm, nd := now.UTC().Date()
	today := time.Date(ny, nm, nd, 0, 0, 0, 0, time.UTC)

	switch {
	case !dob.Before(today):
		fe.add("dateOfBirth", "must be in the past")
	case dob.After(today.AddDate(-MinApplicantAge, 0, 0)):
		fe.add("dateOfBirth", "age must be at least 14")
	}
	return dob
}

func normalizeGender(raw string, fe *fieldErrors) string {
	v := strings.ToLower(strings.TrimSpace(raw))
	switch v {
	case "", GenderMale, GenderFemale, GenderOther:
	default:
		fe.add("gender", "must be male, female or other")
	}
	return v
}

func normalizePhone(raw string, fe *fieldErrors) string {
	v := strings.TrimSpace(raw)
	v = strings.NewReplacer(" ", "", "-", "").Replace(v)
	if v != "" && !phoneValid.MatchString(v) {
		fe.add("phone", "must be 10 to 15 digits, optional leading +")
	}
	return v
}

func normalizeAddress(raw string, fe *fieldErrors) string {
	v := strings.TrimSpace(raw)
	if v == "" {
		return ""
	}
	n := utf8.RuneCountInString(v)
	if n < minAddressRunes || n > maxAddressRunes {
		fe.add("address", "must be 5 to 255 characters")
	}
	return v
}
