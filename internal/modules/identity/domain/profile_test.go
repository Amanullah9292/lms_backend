package domain

import (
	"slices"
	"strings"
	"testing"
	"time"
)

var testNow = time.Date(2026, 12, 13, 15, 0, 0, 0, time.UTC)

func ptr[T any](v T) *T { return &v }

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestValidateProfileUpdate_Empty(t *testing.T) {
	_, err := ValidateProfileUpdate(ProfileUpdate{}, testNow)

	if f := fieldsOf(t, err); len(f) != 1 || f[0] != "profile" {
		t.Fatalf("fields = %v, want [profile]", f)
	}
}

func TestValidateProfileUpdate_CNIC(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{"dashed", "12345-1234567-1", "1234512345671", false},
		{"plain", "1234512345671", "1234512345671", false},
		{"trimmed", " 12345-1234567-1 ", "1234512345671", false},
		{"clear", "", "", false},
		{"12 digits", "123451234567", "", true},
		{"14 digits", "12345123456712", "", true},
		{"wrong dashes", "1234-51234567-1", "", true},
		{"letters", "12345-123456A-1", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ValidateProfileUpdate(ProfileUpdate{CNIC: ptr(tt.in)}, testNow)
			if tt.wantErr {
				if f := fieldsOf(t, err); !slices.Equal(f, []string{"cnic"}) {
					t.Fatalf("fields = %v, want [cnic]", f)
				}
				return
			}

			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if *got.CNIC != tt.want {
				t.Fatalf("got %q, want %q", *got.CNIC, tt.want)
			}
		})
	}
}

func TestValidateProfileUpdate_Phone(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{"local", "03001234567", "03001234567", false},
		{"intl with spaces", "+92 300 1234567", "+923001234567", false},
		{"dashes", "0300-1234567", "03001234567", false},
		{"15 digits", "+123456789012345", "+123456789012345", false},
		{"clear", "", "", false},
		{"9 digits", "123456789", "", true},
		{"16 digits", "1234567890123456", "", true},
		{"letters", "0300ABC4567", "", true},
		{"plus in middle", "0300+1234567", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ValidateProfileUpdate(ProfileUpdate{Phone: ptr(tt.in)}, testNow)
			if tt.wantErr {
				if f := fieldsOf(t, err); !slices.Equal(f, []string{"phone"}) {
					t.Fatalf("fields = %v, want [phone]", f)
				}
				return
			}

			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if *got.Phone != tt.want {
				t.Fatalf("got %q, want %q", *got.Phone, tt.want)
			}
		})
	}
}

func TestValidateProfileUpdate_DateOfBirth(t *testing.T) {
	pkt := time.FixedZone("PKT", 5*60*60)

	tests := []struct {
		name    string
		in      time.Time
		want    time.Time
		wantErr bool
	}{
		{"adult", date(2005, 6, 1), date(2005, 6, 1), false},
		{"exactly 14 today", date(2012, 12, 13), date(2012, 12, 13), false},
		{"one day short of 14", date(2012, 12, 14), time.Time{}, true},
		{"today", date(2026, 12, 13), time.Time{}, true},
		{"future", date(2030, 1, 1), time.Time{}, true},
		{"time part dropped", time.Date(2005, 6, 1, 18, 30, 0, 0, time.UTC), date(2005, 6, 1), false},
		// Calendar date is kept as given, not shifted to UTC.
		{"other zone keeps date", time.Date(2005, 6, 1, 2, 0, 0, 0, pkt), date(2005, 6, 1), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ValidateProfileUpdate(ProfileUpdate{DateOfBirth: ptr(tt.in)}, testNow)
			if tt.wantErr {
				if f := fieldsOf(t, err); !slices.Equal(f, []string{"dateOfBirth"}) {
					t.Fatalf("fields = %v, want [dateOfBirth]", f)
				}
				return
			}

			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if !got.DateOfBirth.Equal(tt.want) || got.DateOfBirth.Location() != time.UTC {
				t.Fatalf("got %v, want %v UTC", *got.DateOfBirth, tt.want)
			}
		})
	}
}

func TestValidateProfileUpdate_Gender(t *testing.T) {
	tests := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"male", "male", false},
		{" Female ", "female", false},
		{"OTHER", "other", false},
		{"", "", false},
		{"unknown", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := ValidateProfileUpdate(ProfileUpdate{Gender: ptr(tt.in)}, testNow)
			if tt.wantErr {
				fieldsOf(t, err)
				return
			}

			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if *got.Gender != tt.want {
				t.Fatalf("got %q, want %q", *got.Gender, tt.want)
			}
		})
	}
}

func TestValidateProfileUpdate_NamesAndAddress(t *testing.T) {
	tests := []struct {
		name      string
		update    ProfileUpdate
		wantField string // "" means valid
	}{
		{"full name ok", ProfileUpdate{FullName: ptr("Ali Khan")}, ""},
		{"full name cannot clear", ProfileUpdate{FullName: ptr("")}, "fullName"},
		{"father name ok", ProfileUpdate{FatherName: ptr("Khan")}, ""},
		{"father name clear", ProfileUpdate{FatherName: ptr("  ")}, ""},
		{"father name too short", ProfileUpdate{FatherName: ptr("K")}, "fatherName"},
		{"address ok", ProfileUpdate{Address: ptr("House 1, Street 2, Lahore")}, ""},
		{"address clear", ProfileUpdate{Address: ptr("")}, ""},
		{"address too short", ProfileUpdate{Address: ptr("abcd")}, "address"},
		{"address too long", ProfileUpdate{Address: ptr(strings.Repeat("a", 256))}, "address"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ValidateProfileUpdate(tt.update, testNow)
			if tt.wantField == "" {
				if err != nil {
					t.Fatalf("err = %v", err)
				}
				return
			}

			if f := fieldsOf(t, err); !slices.Equal(f, []string{tt.wantField}) {
				t.Fatalf("fields = %v, want [%s]", f, tt.wantField)
			}
		})
	}
}

func TestValidateProfileUpdate_ReportsAllFields(t *testing.T) {
	_, err := ValidateProfileUpdate(ProfileUpdate{
		CNIC:   ptr("1"),
		Phone:  ptr("1"),
		Gender: ptr("x"),
	}, testNow)

	got := fieldsOf(t, err)
	if !slices.Equal(got, []string{"cnic", "gender", "phone"}) {
		t.Fatalf("fields = %v, want [cnic gender phone]", got)
	}
}

func TestProfile_Apply(t *testing.T) {
	dob := date(2005, 6, 1)
	at := testNow

	p := Profile{
		UserID:     "u1",
		FullName:   "Ali",
		FatherName: "Khan",
		Phone:      "03001234567",
	}

	got := p.Apply(ProfileUpdate{
		FullName:    ptr("Ali Raza"),
		FatherName:  ptr(""),
		DateOfBirth: &dob,
	}, at)

	if got.FullName != "Ali Raza" {
		t.Errorf("FullName = %q", got.FullName)
	}
	if got.FatherName != "" {
		t.Errorf("FatherName = %q, want cleared", got.FatherName)
	}
	if got.Phone != "03001234567" {
		t.Errorf("Phone = %q, want unchanged", got.Phone)
	}
	if got.DateOfBirth == nil || !got.DateOfBirth.Equal(dob) {
		t.Errorf("DateOfBirth = %v", got.DateOfBirth)
	}
	if !got.UpdatedAt.Equal(at) {
		t.Errorf("UpdatedAt = %v", got.UpdatedAt)
	}

	// Apply must not share the caller's pointer.
	dob = date(1990, 1, 1)
	if !got.DateOfBirth.Equal(date(2005, 6, 1)) {
		t.Error("DateOfBirth aliases caller variable")
	}

	// Original value is not modified.
	if p.FullName != "Ali" {
		t.Error("Apply modified receiver")
	}
}

func TestIsCompleteForApply(t *testing.T) {
	dob := date(2005, 6, 1)
	full := Profile{
		CNIC:        "1234512345671",
		DateOfBirth: &dob,
		Gender:      GenderMale,
		Phone:       "03001234567",
		Address:     "House 1, Lahore",
	}
	matric := Qualification{Type: QualMatric}
	fsc := Qualification{Type: QualFSC}
	oLevel := Qualification{Type: QualOLevel}
	aLevel := Qualification{Type: QualALevel}

	without := func(edit func(*Profile)) Profile {
		p := full
		edit(&p)
		return p
	}

	tests := []struct {
		name string
		p    Profile
		qs   []Qualification
		want bool
	}{
		{"complete", full, []Qualification{matric, fsc}, true},
		{"o/a level", full, []Qualification{oLevel, aLevel}, true},
		{"no qualifications", full, nil, false},
		{"only matric", full, []Qualification{matric}, false},
		{"only intermediate", full, []Qualification{fsc}, false},
		{"unknown type ignored", full, []Qualification{matric, {Type: "phd"}}, false},
		{"no cnic", without(func(p *Profile) { p.CNIC = "" }), []Qualification{matric, fsc}, false},
		{"no dob", without(func(p *Profile) { p.DateOfBirth = nil }), []Qualification{matric, fsc}, false},
		{"no gender", without(func(p *Profile) { p.Gender = "" }), []Qualification{matric, fsc}, false},
		{"no phone", without(func(p *Profile) { p.Phone = "" }), []Qualification{matric, fsc}, false},
		{"no address", without(func(p *Profile) { p.Address = "" }), []Qualification{matric, fsc}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsCompleteForApply(tt.p, tt.qs); got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}
