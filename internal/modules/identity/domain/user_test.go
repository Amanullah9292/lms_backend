package domain

import (
	"errors"
	"strings"
	"testing"
)

// fieldsOf returns the field names in a validation error, or fails.
func fieldsOf(t *testing.T, err error) []string {
	t.Helper()

	if !errors.Is(err, ErrValidation) {
		t.Fatalf("err = %v, want ErrValidation", err)
	}

	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("err = %T, want *ValidationError", err)
	}

	names := make([]string, 0, len(ve.Fields))
	for _, f := range ve.Fields {
		if f.Reason == "" {
			t.Errorf("field %q has empty reason", f.Field)
		}
		names = append(names, f.Field)
	}

	return names
}

func TestNormalizeEmail(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{"plain", "ali@example.com", "ali@example.com", false},
		{"trim and lower", "  Ali.Khan@Example.COM ", "ali.khan@example.com", false},
		{"plus tag", "ali+lms@example.com", "ali+lms@example.com", false},
		{"empty", "", "", true},
		{"spaces only", "   ", "", true},
		{"no at", "ali.example.com", "", true},
		{"display name", "Ali <ali@example.com>", "", true},
		{"two addresses", "a@example.com, b@example.com", "", true},
		{"too long", strings.Repeat("a", 245) + "@example.com", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeEmail(tt.in)
			if tt.wantErr {
				if f := fieldsOf(t, err); len(f) != 1 || f[0] != "email" {
					t.Fatalf("fields = %v, want [email]", f)
				}
				return
			}

			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestValidateFullName(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{"ok", "Ali Khan", "Ali Khan", false},
		{"trimmed", "  Ali  ", "Ali", false},
		{"2 chars", "Al", "Al", false},
		{"urdu 3 runes", "علی", "علی", false},
		{"1 char", "A", "", true},
		{"empty", "", "", true},
		{"120 runes", strings.Repeat("é", 120), strings.Repeat("é", 120), false},
		{"121 runes", strings.Repeat("é", 121), "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ValidateFullName(tt.in)
			if tt.wantErr {
				fieldsOf(t, err)
				return
			}

			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestValidateSignUp_ReportsAllFields(t *testing.T) {
	_, _, err := ValidateSignUp("bad", "A")

	got := fieldsOf(t, err)
	if len(got) != 2 || got[0] != "email" || got[1] != "fullName" {
		t.Fatalf("fields = %v, want [email fullName]", got)
	}
}

func TestValidateSignUp_OK(t *testing.T) {
	email, name, err := ValidateSignUp(" A@B.com ", " Ali ")
	if err != nil {
		t.Fatalf("err = %v", err)
	}

	if email != "a@b.com" || name != "Ali" {
		t.Fatalf("got %q %q", email, name)
	}
}

func TestValidationError_Message(t *testing.T) {
	err := &ValidationError{Fields: []FieldError{
		{Field: "email", Reason: "is required"},
		{Field: "cnic", Reason: "must be 13 digits"},
	}}

	want := "validation failed: email: is required; cnic: must be 13 digits"
	if err.Error() != want {
		t.Fatalf("Error() = %q, want %q", err.Error(), want)
	}
}
