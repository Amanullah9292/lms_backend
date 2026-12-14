package domain

import (
	"strings"
	"time"
	"unicode/utf8"
)

// QualificationType is one of a fixed list of accepted qualifications.
type QualificationType string

const (
	QualMatric QualificationType = "matric"
	QualOLevel QualificationType = "o_level"
	QualFSC    QualificationType = "fsc"
	QualICS    QualificationType = "ics"
	QualICom   QualificationType = "icom"
	QualFA     QualificationType = "fa"
	QualALevel QualificationType = "a_level"
	QualDAE    QualificationType = "dae"
)

// QualificationLevel groups types: admissions need one of each level.
type QualificationLevel string

const (
	LevelMatric       QualificationLevel = "matric"
	LevelIntermediate QualificationLevel = "intermediate"
)

// Level returns the level of t, or "" when t is not a known type.
func (t QualificationType) Level() QualificationLevel {
	switch t {
	case QualMatric, QualOLevel:
		return LevelMatric
	case QualFSC, QualICS, QualICom, QualFA, QualALevel, QualDAE:
		return LevelIntermediate
	default:
		return ""
	}
}

// Valid reports whether t is a known type.
func (t QualificationType) Valid() bool { return t.Level() != "" }

// Qualification is one exam result held by a user.
type Qualification struct {
	ID            string
	UserID        UserID
	Type          QualificationType
	Board         string
	PassingYear   int
	ObtainedMarks int
	TotalMarks    int
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// Percentage returns obtained / total × 100, or 0 when total is not positive.
func (q Qualification) Percentage() float64 {
	if q.TotalMarks <= 0 {
		return 0
	}

	return float64(q.ObtainedMarks) / float64(q.TotalMarks) * 100
}

const (
	minPassingYear = 1950
	maxTotalMarks  = 2000
	minBoardRunes  = 2
	maxBoardRunes  = 120
)

// ValidateQualification normalizes q's input fields and reports every
// invalid one together. now bounds the passing year.
func ValidateQualification(q Qualification, now time.Time) (Qualification, error) {
	var fe fieldErrors

	q.Type = QualificationType(strings.ToLower(strings.TrimSpace(string(q.Type))))
	if !q.Type.Valid() {
		fe.add("type", "must be one of matric, o_level, fsc, ics, icom, fa, a_level, dae")
	}

	q.Board = strings.TrimSpace(q.Board)
	if n := utf8.RuneCountInString(q.Board); n < minBoardRunes || n > maxBoardRunes {
		fe.add("board", "must be 2 to 120 characters")
	}

	if q.PassingYear < minPassingYear || q.PassingYear > now.UTC().Year() {
		fe.add("passingYear", "must be between 1950 and the current year")
	}

	totalOK := q.TotalMarks >= 1 && q.TotalMarks <= maxTotalMarks
	if !totalOK {
		fe.add("totalMarks", "must be 1 to 2000")
	}

	if q.ObtainedMarks < 0 || (totalOK && q.ObtainedMarks > q.TotalMarks) {
		fe.add("obtainedMarks", "must be 0 to totalMarks")
	}

	return q, fe.err()
}
