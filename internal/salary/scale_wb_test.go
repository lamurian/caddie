package salary

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// loadWorldBank is the fictional fetched scale with the recipe's rules.
func loadWorldBank(t *testing.T) *Scale {
	t.Helper()
	s, err := Load(testScales, "world-bank-group")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// The recipe gives the fetched scale its terms: net dollars, ranges only.
func TestWorldBankScaleShape(t *testing.T) {
	s := loadWorldBank(t)
	if len(s.Grades) != 11 || s.Basis != BasisNet || s.Currency != "USD" || s.EntryStep != nil {
		t.Errorf("grades %d, basis %s %s, entry %v", len(s.Grades), s.Basis, s.Currency, s.EntryStep)
	}
}

func TestWorldBankLookupCallsItAMidpoint(t *testing.T) {
	r, err := loadWorldBank(t).Lookup(Query{Grade: "gf", Station: "Washington, DC", Today: day("2026-12-25")})
	if err != nil {
		t.Fatal(err)
	}
	if r.First.Amount != 70000 || r.Midpoint.Amount != 75000 || r.Last.Amount != 80000 {
		t.Errorf("got %+v %+v %+v", r.First, r.Midpoint, r.Last)
	}
	if r.Entry != nil || r.PostAdjustment != nil || len(r.Warnings) != 0 {
		t.Errorf("got entry %+v, adjustment %+v, warnings %v", r.Entry, r.PostAdjustment, r.Warnings)
	}
	out, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"midpoint":{"amount":75000}`) ||
		strings.Contains(string(out), `"median"`) || strings.Contains(string(out), `"mean"`) {
		t.Errorf("got %s", out)
	}
	if !strings.Contains(r.Note, "Washington DC") || !strings.Contains(r.Note, "not a median") {
		t.Errorf("note %q", r.Note)
	}
}

func TestWorldBankContracts(t *testing.T) {
	s := loadWorldBank(t)
	for _, kind := range []string{"consultancy", "Short-Term Consultant", "short term temporary", "Internship"} {
		if _, err := s.Lookup(Query{Grade: "GF", Contract: kind}); !errors.Is(err, ErrExcluded) {
			t.Errorf("%q: %v, want excluded", kind, err)
		}
	}
	// Extended-term appointments are staff appointments on a salary scale.
	for _, kind := range s.AppliesTo {
		if s.Excluded(kind) {
			t.Errorf("%q is excluded", kind)
		}
	}
}
