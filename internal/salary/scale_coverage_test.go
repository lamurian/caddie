package salary

import (
	"errors"
	"testing"
)

func TestCoverage(t *testing.T) {
	cases := []struct {
		scale, location string
		want            error
		conditional     bool
	}{
		{"world-bank-group", "Washington, DC", nil, false},
		{"world-bank-group", "Washington, D.C., United States", nil, false},
		{"world-bank-group", "Washington", nil, true},
		{"world-bank-group", "Washington D.C. Headquarters", nil, false},
		{"world-bank-group", "Headquarters", nil, true},
		{"world-bank-group", "Regional Headquarters, Dakar", ErrNotCovered, false},
		{"asian-development-bank-hq-local", "Manila - Philippines", nil, false},
		{"world-bank-group", "Seattle, Washington", ErrNotCovered, false},
		{"world-bank-group", "Dhaka, Bangladesh", ErrNotCovered, false},
		{"world-bank-group", "Multiple locations", nil, true},
		{"world-bank-group", "", nil, true},
		{"asian-development-bank-hq-local", "Manila, Philippines", nil, false},
		{"asian-development-bank-hq-local", "Asian Development Bank Headquarters", nil, false},
		{"asian-development-bank-hq-local", "Philippines", nil, true},
		{"asian-development-bank-hq-local", "Cebu, Philippines", ErrNotCovered, false},
		{"asian-development-bank", "Dhaka, Bangladesh", nil, false},
		{"un-common-system", "Anywhere", nil, false},
	}
	for _, c := range cases {
		s, err := Load("../../pay-scales", c.scale)
		if err != nil {
			t.Fatal(err)
		}
		got, err := s.Stations.check(c.location)
		if !errors.Is(err, c.want) || (got != "") != c.conditional {
			t.Errorf("%s %q: %q, %v", c.scale, c.location, got, err)
		}
	}
}

func TestCoverageIsValidated(t *testing.T) {
	for _, c := range []Coverage{{}, {Covers: "X"}, {Covers: "X", Places: []string{" "}}} {
		s := &Scale{Stations: &c}
		if err := s.validateStations(); !errors.Is(err, ErrBadScale) {
			t.Errorf("%+v: %v", c, err)
		}
	}
}

func TestExcludedKinds(t *testing.T) {
	cases := []struct {
		scale, contract, title string
		excluded               bool
	}{
		{"world-bank-group", "Extended Term Consultant", "", false},
		{"world-bank-group", "", "Short-Term Consultant", true},
		{"world-bank-group", "STC", "", true},
		{"world-bank-group", "", "ET Consultant", false},
		{"un-common-system", "IC", "", true},
		{"world-bank-group", "consultant", "", true},
		{"un-common-system", "Extended Term Consultant", "", true},
		{"un-common-system", "contractor", "", true},
		{"un-common-system", "", "International Health Officer", false},
		{"un-common-system", "", "Internal Auditor", false},
		{"un-common-system", "temporary", "", false},
		{"un-common-system", "fixed-term 2 years", "Temporary Staffing Lead", false},
		{"asian-development-bank", "temporary", "", true},
	}
	for _, c := range cases {
		s, err := Load("../../pay-scales", c.scale)
		if err != nil {
			t.Fatal(err)
		}
		_, excluded := s.excludedKind(postKinds(c.contract, c.title, ""))
		if excluded != c.excluded {
			t.Errorf("%s %q %q: excluded %v", c.scale, c.contract, c.title, excluded)
		}
	}
}
