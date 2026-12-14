package domain

import (
	"math"
	"slices"
	"strings"
	"testing"
)

func TestQualificationType_Level(t *testing.T) {
	tests := []struct {
		typ  QualificationType
		want QualificationLevel
	}{
		{QualMatric, LevelMatric},
		{QualOLevel, LevelMatric},
		{QualFSC, LevelIntermediate},
		{QualICS, LevelIntermediate},
		{QualICom, LevelIntermediate},
		{QualFA, LevelIntermediate},
		{QualALevel, LevelIntermediate},
		{QualDAE, LevelIntermediate},
		{"phd", ""},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(string(tt.typ), func(t *testing.T) {
			if got := tt.typ.Level(); got != tt.want {
				t.Fatalf("Level() = %q, want %q", got, tt.want)
			}
			if got := tt.typ.Valid(); got != (tt.want != "") {
				t.Fatalf("Valid() = %v", got)
			}
		})
	}
}

func TestQualification_Percentage(t *testing.T) {
	tests := []struct {
		name            string
		obtained, total int
		want            float64
	}{
		{"FSC 880/1100", 880, 1100, 80},
		{"matric 1000/1100", 1000, 1100, 90.909090},
		{"zero", 0, 1100, 0},
		{"full", 1100, 1100, 100},
		{"zero total", 10, 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := Qualification{ObtainedMarks: tt.obtained, TotalMarks: tt.total}
			if got := q.Percentage(); math.Abs(got-tt.want) > 1e-4 {
				t.Fatalf("Percentage() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidateQualification(t *testing.T) {
	valid := Qualification{
		Type:          QualFSC,
		Board:         "BISE Lahore",
		PassingYear:   2025,
		ObtainedMarks: 880,
		TotalMarks:    1100,
	}

	with := func(edit func(*Qualification)) Qualification {
		q := valid
		edit(&q)
		return q
	}

	tests := []struct {
		name       string
		q          Qualification
		wantFields []string // nil means valid
	}{
		{"valid", valid, nil},
		{"type normalized", with(func(q *Qualification) { q.Type = " FSC " }), nil},
		{"current year", with(func(q *Qualification) { q.PassingYear = 2026 }), nil},
		{"1950", with(func(q *Qualification) { q.PassingYear = 1950 }), nil},
		{"obtained 0", with(func(q *Qualification) { q.ObtainedMarks = 0 }), nil},
		{"obtained = total", with(func(q *Qualification) { q.ObtainedMarks = 1100 }), nil},
		{"total 2000", with(func(q *Qualification) { q.TotalMarks = 2000 }), nil},
		{"unknown type", with(func(q *Qualification) { q.Type = "phd" }), []string{"type"}},
		{"board short", with(func(q *Qualification) { q.Board = " B " }), []string{"board"}},
		{"board long", with(func(q *Qualification) { q.Board = strings.Repeat("b", 121) }), []string{"board"}},
		{"year 1949", with(func(q *Qualification) { q.PassingYear = 1949 }), []string{"passingYear"}},
		{"next year", with(func(q *Qualification) { q.PassingYear = 2027 }), []string{"passingYear"}},
		{"total 0", with(func(q *Qualification) { q.TotalMarks = 0 }), []string{"totalMarks"}},
		{"total 2001", with(func(q *Qualification) { q.TotalMarks = 2001 }), []string{"totalMarks"}},
		{"obtained negative", with(func(q *Qualification) { q.ObtainedMarks = -1 }), []string{"obtainedMarks"}},
		{"obtained > total", with(func(q *Qualification) { q.ObtainedMarks = 1101 }), []string{"obtainedMarks"}},
		{"many bad", Qualification{}, []string{"type", "board", "passingYear", "totalMarks"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ValidateQualification(tt.q, testNow)
			if tt.wantFields == nil {
				if err != nil {
					t.Fatalf("err = %v", err)
				}
				if !got.Type.Valid() {
					t.Fatalf("Type = %q not normalized", got.Type)
				}
				return
			}

			if f := fieldsOf(t, err); !slices.Equal(f, tt.wantFields) {
				t.Fatalf("fields = %v, want %v", f, tt.wantFields)
			}
		})
	}
}
