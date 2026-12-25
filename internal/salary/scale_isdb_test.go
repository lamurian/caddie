package salary

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

const isdbChecked = "https://careers.isdb.org/content/Why-work-for-IsDB/?locale=en_GB"

func loadIsDBScale(t *testing.T) *Scale {
	t.Helper()
	s, err := Load("../../pay-scales", "islamic-development-bank")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// IsDB publishes no scale, so the file records the check and holds no figures.
func TestIsDBScaleUnavailable(t *testing.T) {
	s := loadIsDBScale(t)
	if s.Status != StatusUnavailable || s.Checked != isdbChecked || s.CheckedOn != "2026-12-25" {
		t.Errorf("status %q, checked %q on %q", s.Status, s.Checked, s.CheckedOn)
	}
	if len(s.Grades) != 0 || s.PostAdjustment != nil || s.EntryStep != nil || s.Currency != "" {
		t.Errorf("an unavailable scale holds figures: %+v", s)
	}
}

// Any grade on an IsDB notice gets the same answer: no published scale. P3 and
// P4 look like UN grades and must not borrow their figures.
func TestIsDBLookupSaysNoPublishedScale(t *testing.T) {
	s := loadIsDBScale(t)
	for _, grade := range []string{"P3", "P4", "E2", "unknown", ""} {
		r, err := s.Lookup(Query{Grade: grade, Station: "Jeddah", Today: day("2026-12-25")})
		if err != nil {
			t.Fatalf("Lookup(%q) = %v", grade, err)
		}
		points := []*Point{r.First, r.Last, r.Entry, r.Midpoint}
		if slices.ContainsFunc(points, func(p *Point) bool { return p != nil }) || r.PostAdjustment != nil {
			t.Errorf("%q: figures from a scale that is not published: %+v", grade, r)
		}
		want := []Ref{{Kind: "checked", URL: isdbChecked, Effective: "2026-12-25"}}
		if r.Status != StatusUnavailable || !slices.Equal(r.Sources, want) || len(r.Warnings) != 0 {
			t.Errorf("%q: status %q, sources %+v, warnings %v", grade, r.Status, r.Sources, r.Warnings)
		}
		if !strings.Contains(r.Note, "no published figures") {
			t.Errorf("%q: note does not say there is no published scale: %q", grade, r.Note)
		}
	}
}

func TestIsDBResultHasNoAmounts(t *testing.T) {
	r, err := loadIsDBScale(t).Lookup(Query{Grade: "P4", Today: day("2028-06-01")})
	if err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"amount"`, `"first"`, `"currency"`, `"basis"`, `"mean"`, `"median"`} {
		if strings.Contains(string(out), key) {
			t.Errorf("result holds %s: %s", key, out)
		}
	}
	if len(r.Warnings) != 1 || !strings.Contains(r.Warnings[0], "check for a newer one") {
		t.Errorf("an old check draws no warning: %v", r.Warnings)
	}
}
