package domain

import (
	"errors"
	"testing"
)

func TestValidateCode(t *testing.T) {
	tests := []struct {
		name string
		code string
		ok   bool
	}{
		{"valid", "PBK001", true},
		{"valid other", "ISB999", true},
		{"lowercase", "pbk001", false},
		{"mixed case", "Pbk001", false},
		{"too short", "PB001", false},
		{"too long", "PBKX001", false},
		{"four digits", "PBK0001", false},
		{"digits first", "001PBK", false},
		{"space around", " PBK001", false},
		{"empty", "", false},
		{"uuid", "3f2a8c1e-0000-4000-8000-000000000000", false},
		{"non ascii letters", "ÄBC001", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateCode(tc.code)

			if tc.ok && err != nil {
				t.Fatalf("ValidateCode(%q) = %v, want nil", tc.code, err)
			}

			if !tc.ok && !errors.Is(err, ErrInvalidID) {
				t.Fatalf("ValidateCode(%q) = %v, want ErrInvalidID", tc.code, err)
			}
		})
	}
}

func TestNormalizeAndValidateCampusCode(t *testing.T) {
	base := Campus{
		Name: "Peshawar Campus",
		Location: Location{
			Address: "Main Road",
			City:    "Peshawar",
			Region:  "KP",
			Country: "Pakistan",
		},
		Area: Area{Value: 10, Unit: Acres},
	}

	valid := base
	valid.Code = "PBK001"

	got, err := NormalizeAndValidateCampus(valid)
	if err != nil {
		t.Fatalf("valid campus: %v", err)
	}

	if got.Code != "PBK001" {
		t.Fatalf("code = %q, want PBK001", got.Code)
	}

	lower := base
	lower.Code = "pbk001"

	if _, err := NormalizeAndValidateCampus(lower); !errors.Is(err, ErrInvalidCampus) {
		t.Fatalf("lowercase code: err = %v, want ErrInvalidCampus", err)
	}
}
