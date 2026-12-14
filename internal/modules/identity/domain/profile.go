package domain

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// Gender values accepted in a profile.
const (
	GenderMale   = "male"
	GenderFemale = "female"
	GenderOther  = "other"
)

// MinApplicantAge is the minimum age, in whole years, for a date of birth.
const MinApplicantAge = 14

// Profile holds personal data for a user.
//
// DateOfBirth is a date only, stored as UTC midnight.
type Profile struct {
	UserID      UserID
	FullName    string
	FatherName  string
	CNIC        string // 13 digits, no dashes
	DateOfBirth *time.Time
	Gender      string
	Phone       string // optional '+' then digits
	Address     string
	UpdatedAt   time.Time
}

// ProfileUpdate is a partial profile change.
//
// A nil field is left unchanged. A non-nil empty string clears the
// field, except FullName, which cannot be cleared. DateOfBirth can be
// set but not cleared.
type ProfileUpdate struct {
	FullName    *string
	FatherName  *string
	CNIC        *string
	DateOfBirth *time.Time
	Gender      *string
	Phone       *string
	Address     *string
}

var (
	cnicDashed = regexp.MustCompile(`^\d{5}-\d{7}-\d$`)
	cnicPlain  = regexp.MustCompile(`^\d{13}$`)
	phoneValid = regexp.MustCompile(`^\+?\d{10,15}$`)
)

const (
	minAddressRunes = 5
	maxAddressRunes = 255
)

// ValidateProfileUpdate normalizes the supplied fields and reports every
// invalid one together. At least one field must be supplied. now is used
// for date-of-birth checks.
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

// Apply returns p with the (already validated) update applied.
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

// IsCompleteForApply reports whether a user may submit an admission
// application: CNIC, date of birth, gender, phone and address are set,
// and there is at least one matric-level and one intermediate-level
// qualification.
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

func normalizeCNIC(raw string, fe *fieldErrors) string {
	v := strings.TrimSpace(raw)
	if v == "" {
		return v // clear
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

// normalizeDOB keeps the calendar date as given and stores it as
// UTC midnight.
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
		return v // clear
	}

	n := utf8.RuneCountInString(v)
	if n < minAddressRunes || n > maxAddressRunes {
		fe.add("address", "must be 5 to 255 characters")
	}

	return v
}
