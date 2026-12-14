package domain

import "regexp"

// ScopeKind says where an assignment applies.
type ScopeKind string

const (
	ScopeUniversity ScopeKind = "university"
	ScopeCampus     ScopeKind = "campus"
)

// campusCodePattern matches the campus module's code rule (PBK001). It is
// repeated here so access does not import the campus domain.
var campusCodePattern = regexp.MustCompile(`^[A-Z]{3}[0-9]{3}$`)

// Scope is the university as a whole or one campus.
type Scope struct {
	Kind       ScopeKind
	CampusCode string // set only for ScopeCampus
}

// University returns the university scope.
func University() Scope { return Scope{Kind: ScopeUniversity} }

// Campus returns the scope of one campus, or ErrInvalidScope when code
// is not a valid campus code (capitals only, no trimming).
func Campus(code string) (Scope, error) {
	s := Scope{Kind: ScopeCampus, CampusCode: code}
	if err := s.Validate(); err != nil {
		return Scope{}, err
	}

	return s, nil
}

// Validate reports ErrInvalidScope for a malformed scope.
func (s Scope) Validate() error {
	switch s.Kind {
	case ScopeUniversity:
		if s.CampusCode == "" {
			return nil
		}
	case ScopeCampus:
		if campusCodePattern.MatchString(s.CampusCode) {
			return nil
		}
	}

	return ErrInvalidScope
}

// Covers reports whether an assignment in s applies to target. The
// university scope covers every campus; a campus covers only itself.
func (s Scope) Covers(target Scope) bool {
	switch s.Kind {
	case ScopeUniversity:
		return true
	case ScopeCampus:
		return target.Kind == ScopeCampus && target.CampusCode == s.CampusCode
	default:
		return false
	}
}

func (s Scope) String() string {
	if s.Kind == ScopeCampus {
		return "campus:" + s.CampusCode
	}

	return string(s.Kind)
}
