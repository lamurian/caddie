package salary

import (
	"errors"
	"fmt"
	"testing"
)

const (
	adbInternational = "asian-development-bank"
	adbLocal         = "asian-development-bank-hq-local"
)

func loadADB(t *testing.T, id string) *Scale {
	t.Helper()
	s, err := Load(testScales, id)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestADBScaleShape(t *testing.T) {
	for id, grades := range map[string]int{adbInternational: 7, adbLocal: 8} {
		s := loadADB(t, id)
		if len(s.Grades) != grades || s.EntryStep != nil {
			t.Errorf("%s: %d grades, entry %v", id, len(s.Grades), s.EntryStep)
		}
	}
}

// A range scale gives its printed ends and midpoint, and no entry step.
func TestADBRanges(t *testing.T) {
	cases := []struct {
		id, grade, basis, currency string
		min, mid, max              float64
	}{
		{adbInternational, "TI1", BasisNet, "USD", 100000, 120000, 140000},
		{adbLocal, "TL8", BasisGross, "PHP", 1700000, 1900000, 2100000},
	}
	for _, c := range cases {
		r, err := loadADB(t, c.id).Lookup(Query{Grade: c.grade})
		if err != nil {
			t.Fatal(err)
		}
		got := fmt.Sprint(r.Basis, r.Currency, r.First.Amount, r.Midpoint.Amount, r.Last.Amount)
		if want := fmt.Sprint(c.basis, c.currency, c.min, c.mid, c.max); got != want || r.Entry != nil {
			t.Errorf("%s: got %s (entry %v), want %s", c.grade, got, r.Entry, want)
		}
	}
}

func TestADBExclusions(t *testing.T) {
	outside := []string{"consultancy", "Individual contractor", "Internship", "secondment", "temporary"}
	cases := map[string][]string{
		adbInternational: append([]string{"local staff", "National staff", "General Service"}, outside...),
		adbLocal:         append([]string{"International staff"}, outside...),
	}
	for id, kinds := range cases {
		s := loadADB(t, id)
		for _, kind := range kinds {
			_, err := s.Lookup(Query{Grade: "TI1", Contract: kind})
			if !errors.Is(err, ErrExcluded) {
				t.Errorf("%s: %q gave %v, want ErrExcluded", id, kind, err)
			}
		}
	}
}
