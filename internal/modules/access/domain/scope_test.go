package domain_test

import (
	"errors"
	"testing"

	"github.com/mac/fuuast_lms/internal/modules/access/domain"
)

func TestCampusScope(t *testing.T) {
	for _, code := range []string{"PBK001", "ISB999"} {
		s, err := domain.Campus(code)
		if err != nil || s.Kind != domain.ScopeCampus || s.CampusCode != code {
			t.Fatalf("Campus(%q) = %+v, %v", code, s, err)
		}
	}

	for _, code := range []string{"", "pbk001", "PBK01", "PBK0011", " PBK001", "PB1001"} {
		if _, err := domain.Campus(code); !errors.Is(err, domain.ErrInvalidScope) {
			t.Fatalf("Campus(%q) err = %v, want ErrInvalidScope", code, err)
		}
	}
}

func TestScopeValidate(t *testing.T) {
	tests := []struct {
		name  string
		scope domain.Scope
		ok    bool
	}{
		{"university", domain.University(), true},
		{"university with code", domain.Scope{Kind: domain.ScopeUniversity, CampusCode: "PBK001"}, false},
		{"campus", domain.Scope{Kind: domain.ScopeCampus, CampusCode: "PBK001"}, true},
		{"campus without code", domain.Scope{Kind: domain.ScopeCampus}, false},
		{"empty", domain.Scope{}, false},
		{"unknown kind", domain.Scope{Kind: "planet"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.scope.Validate(); (err == nil) != tt.ok {
				t.Fatalf("Validate = %v, want ok=%v", err, tt.ok)
			}
		})
	}
}

func TestCovers(t *testing.T) {
	pbk, _ := domain.Campus("PBK001")
	isb, _ := domain.Campus("ISB001")
	uni := domain.University()

	tests := []struct {
		name           string
		holder, target domain.Scope
		want           bool
	}{
		{"university covers campus", uni, pbk, true},
		{"university covers university", uni, uni, true},
		{"campus covers itself", pbk, pbk, true},
		{"campus not other campus", pbk, isb, false},
		{"campus not university", pbk, uni, false},
		{"empty covers nothing", domain.Scope{}, pbk, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.holder.Covers(tt.target); got != tt.want {
				t.Fatalf("Covers = %v, want %v", got, tt.want)
			}
		})
	}

	if pbk.String() != "campus:PBK001" || uni.String() != "university" {
		t.Fatalf("String = %q, %q", pbk.String(), uni.String())
	}
}
