// Package domain holds identity types, validation rules, and errors.
// It has no dependencies outside the standard library.
package domain

import (
	"errors"
	"strings"
)

var (
	// ErrValidation is the root of every input validation failure.
	// Use errors.As with *ValidationError to read field details.
	ErrValidation = errors.New("validation failed")

	ErrEmailTaken            = errors.New("email already registered")
	ErrUserNotFound          = errors.New("user not found")
	ErrQualificationNotFound = errors.New("qualification not found")
	ErrInvalidCredentials    = errors.New("invalid credentials")
)

// FieldError describes one invalid input field.
// Reason is safe to show to the end user.
type FieldError struct {
	Field  string
	Reason string
}

// ValidationError collects every invalid field found in one input.
// errors.Is(err, ErrValidation) reports true for it.
type ValidationError struct {
	Fields []FieldError
}

func (e *ValidationError) Error() string {
	parts := make([]string, 0, len(e.Fields))
	for _, f := range e.Fields {
		parts = append(parts, f.Field+": "+f.Reason)
	}

	return ErrValidation.Error() + ": " + strings.Join(parts, "; ")
}

func (e *ValidationError) Unwrap() error { return ErrValidation }

// fieldErrors accumulates field errors during validation.
type fieldErrors struct {
	list []FieldError
}

func (f *fieldErrors) add(field, reason string) {
	f.list = append(f.list, FieldError{Field: field, Reason: reason})
}

// err returns nil when nothing was added.
func (f *fieldErrors) err() error {
	if len(f.list) == 0 {
		return nil
	}

	return &ValidationError{Fields: f.list}
}
