package salary

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func day(s string) time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestLookupWithStation(t *testing.T) {
	r, err := load(t, goodScale).Lookup(Query{Grade: "p2", Station: "Atlantis", Today: day("2026-12-25")})
	if err != nil {
		t.Fatal(err)
	}
	want := Point{Step: 1, Amount: 100, Gross: 120, TakeHome: 150}
	if r.Grade != "P-2" || *r.First != want || *r.Entry != want || r.Last.TakeHome != 165 {
		t.Errorf("got %s first %+v entry %+v last %+v", r.Grade, r.First, r.Entry, r.Last)
	}
	if !r.PostAdjustment.Known || *r.PostAdjustment.Multiplier != 50 || len(r.Sources) != 2 {
		t.Errorf("post adjustment %+v, sources %+v", r.PostAdjustment, r.Sources)
	}
	if r.Basis != "net" || r.Currency != "USD" || r.Period != "year" || len(r.Warnings) != 0 {
		t.Errorf("got %+v", r)
	}
}

func TestLookupStations(t *testing.T) {
	s := load(t, goodScale)
	cases := []struct{ station, want string }{
		{"Atlantis", "Atlantis"},
		{"  atlántis ", "Atlantis"},
		{"Poseidonis, Atlantis", "Atlantis"},
		{"Zenda, Ruritania", "Ruritania, Zenda"},
		{"Strelsau (Ruritania)", "Ruritania, Strelsau"},
		{"Ruritania", ""},
		{"Atlantis / Strelsau", ""},
		{"Lemuria", ""},
		{"", ""},
	}
	for _, c := range cases {
		r, err := s.Lookup(Query{Grade: "P-3", Station: c.station})
		if err != nil {
			t.Fatal(err)
		}
		pa := r.PostAdjustment
		if pa.Station != c.want || pa.Known != (c.want != "") {
			t.Errorf("station %q matched %q, want %q", c.station, pa.Station, c.want)
		}
		if !pa.Known && (r.First.TakeHome != 0 || !strings.Contains(pa.Note, "not known")) {
			t.Errorf("station %q: take-home %v, note %q", c.station, r.First.TakeHome, pa.Note)
		}
	}
}

func TestLookupStale(t *testing.T) {
	s := load(t, goodScale)
	cases := []struct {
		today string
		want  int
	}{
		{"2027-04-01", 0}, {"2027-04-02", 1}, {"2027-09-02", 2},
	}
	for _, c := range cases {
		r, err := s.Lookup(Query{Grade: "P-2", Today: day(c.today)})
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Warnings) != c.want {
			t.Errorf("%s: warnings %v, want %d", c.today, r.Warnings, c.want)
		}
	}
}

func TestLookupRangeHasNoEntryOrStatistics(t *testing.T) {
	r, err := load(t, rangeScale).Lookup(Query{Grade: "g f"})
	if err != nil {
		t.Fatal(err)
	}
	if r.First.Amount != 100 || r.Last.Amount != 200 || r.Midpoint.Amount != 150 {
		t.Errorf("got %+v %+v %+v", r.First, r.Last, r.Midpoint)
	}
	if r.Entry != nil || r.PostAdjustment != nil {
		t.Errorf("entry %+v, post adjustment %+v", r.Entry, r.PostAdjustment)
	}
	out, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, word := range []string{`"mean"`, `"median"`, `"average"`} {
		if strings.Contains(string(out), word) {
			t.Errorf("result has %s: %s", word, out)
		}
	}
}

func TestLookupUnavailable(t *testing.T) {
	r, err := load(t, unavailableScale).Lookup(Query{Grade: "A", Today: day("2028-01-01")})
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != StatusUnavailable || r.First != nil || r.Note == "" {
		t.Errorf("got %+v", r)
	}
	if r.Sources[0].URL != "https://example.org/careers" || len(r.Warnings) != 1 {
		t.Errorf("sources %+v, warnings %v", r.Sources, r.Warnings)
	}
}

func TestLookupRefuses(t *testing.T) {
	s := load(t, goodScale)
	if _, err := s.Lookup(Query{Grade: "G-5"}); !errors.Is(err, ErrUnknownGrade) {
		t.Errorf("unknown grade: %v", err)
	}
	q := Query{Grade: "P-2", Contract: "Individual Contractor"}
	if _, err := s.Lookup(q); !errors.Is(err, ErrExcluded) {
		t.Errorf("excluded contract: %v", err)
	}
}
