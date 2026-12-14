package domain

import (
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
)

// UserID identifies a user (UUID string).
type UserID string

// UserStatus is the account state.
type UserStatus string

const (
	UserActive   UserStatus = "active"
	UserDisabled UserStatus = "disabled"
)

// User is an account. Applicants, students and staff all use it;
// what a user may do comes from roles (M2), not from this type.
//
// PasswordHash is internal and must never leave the application layer.
type User struct {
	ID           UserID
	Email        string
	PasswordHash string
	Status       UserStatus
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

const (
	maxEmailBytes = 254
	minNameRunes  = 2
	maxNameRunes  = 120
)

// NormalizeEmail trims and lowercases raw and checks it is a plain
// address (no display name), at most 254 bytes.
func NormalizeEmail(raw string) (string, error) {
	var fe fieldErrors
	email := normalizeEmail(raw, &fe)

	return email, fe.err()
}

// ValidateFullName trims name and checks its length (2–120 characters).
func ValidateFullName(name string) (string, error) {
	var fe fieldErrors
	name = normalizeName("fullName", name, &fe)

	return name, fe.err()
}

// ValidateSignUp normalizes sign-up fields and reports every invalid
// one together. Password length is enforced by the password hasher.
func ValidateSignUp(email, fullName string) (string, string, error) {
	var fe fieldErrors

	email = normalizeEmail(email, &fe)
	fullName = normalizeName("fullName", fullName, &fe)

	return email, fullName, fe.err()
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
