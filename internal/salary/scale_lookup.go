package salary

import (
	"fmt"
	"math"
	"slices"
	"time"
)

// staleMonths is the age after which a published figure draws a warning.
const staleMonths = 15

// Excluded reports whether the scale excludes a contract kind. Kinds compare
// without case or punctuation.
func (s *Scale) Excluded(kind string) bool {
	return slices.ContainsFunc(s.Excludes, func(k string) bool {
		return placeWords(k) == placeWords(kind)
	})
}

// Lookup returns the first, last and usual entry step of a grade, with the
// take-home pay when the duty station's post adjustment is known. It refuses a
// kind of post the scale excludes and a duty station it does not cover. An
// unavailable scale gives a result with that status and no figures.
func (s *Scale) Lookup(q Query) (Result, error) {
	if s.Excluded(q.Contract) {
		return Result{}, fmt.Errorf("%w: %s excludes %q", ErrExcluded, s.ID, q.Contract)
	}
	if kind, ok := s.excludedKind(postKinds(q.Contract, q.Title, q.Grade)); ok {
		return Result{}, fmt.Errorf("%w: %s excludes %s", ErrExcluded, s.ID, kind)
	}
	r := Result{Scale: s.ID, Name: s.Name, Status: s.Status, Grade: q.Grade, Note: s.Note}
	if s.Status == StatusUnavailable {
		r.Sources = []Ref{{Kind: "checked", URL: s.Checked, Effective: s.CheckedOn}}
		r.warnStale("the check for a pay scale", s.CheckedOn, q.Today)
		return r, nil
	}
	conditional, err := s.Stations.check(q.Station)
	if err != nil {
		return Result{}, err
	}
	r.Conditional = conditional
	name, g, err := s.grade(q.Grade)
	if err != nil {
		return Result{}, err
	}
	r.Grade, r.Basis, r.Currency, r.Period = name, s.Basis, s.Currency, s.Period
	r.fill(g, s.EntryStep)
	r.Sources = []Ref{{Kind: "pay scale", URL: s.Source, Effective: s.Effective}}
	r.warnStale("the pay scale", s.Effective, q.Today)
	r.adjust(s.PostAdjustment, q)
	return r, nil
}

func (s *Scale) grade(asked string) (string, Grade, error) {
	for name, g := range s.Grades {
		if gradeKey(name) == gradeKey(asked) {
			return name, g, nil
		}
	}
	return "", Grade{}, fmt.Errorf("%w: %q on %s", ErrUnknownGrade, asked, s.ID)
}

func (r *Result) fill(g Grade, entry *EntryStep) {
	if len(g.Steps) == 0 {
		r.First, r.Last = &Point{Amount: g.Min}, &Point{Amount: g.Max}
		if g.Mid != 0 {
			r.Midpoint = &Point{Amount: g.Mid}
		}
		return
	}
	r.First, r.Last = step(g, 1), step(g, len(g.Steps))
	if entry != nil {
		r.Entry, r.EntryRule = step(g, entry.Step), entry
	}
}

func step(g Grade, n int) *Point {
	p := &Point{Step: n, Amount: g.Steps[n-1]}
	if len(g.GrossSteps) > 0 {
		p.Gross = g.GrossSteps[n-1]
	}
	return p
}

// adjust applies net x (1 + multiplier/100), rounded to a whole unit.
func (r *Result) adjust(pa *PostAdjustment, q Query) {
	if pa == nil {
		return
	}
	r.Sources = append(r.Sources, Ref{
		Kind: "post adjustment", URL: pa.Source, Effective: pa.Effective, Circular: pa.Circular,
	})
	r.warnStale("the post adjustment", pa.Effective, q.Today)
	name, ok := pa.station(q.Station)
	if !ok {
		r.PostAdjustment = &Adjustment{Note: unknownStation(q.Station)}
		return
	}
	m := pa.Stations[name]
	r.PostAdjustment = &Adjustment{Known: true, Station: name, Multiplier: &m, Note: pa.Note}
	for _, p := range []*Point{r.First, r.Last, r.Entry, r.Midpoint} {
		if p != nil {
			p.TakeHome = math.Round(p.Amount * (1 + m/100))
		}
	}
}

func unknownStation(station string) string {
	if station == "" {
		return "no duty station given; take-home pay is not known"
	}
	return fmt.Sprintf("post adjustment is not known for %q; take-home pay is not known", station)
}

func (r *Result) warnStale(what, date string, today time.Time) {
	since, err := time.Parse(time.DateOnly, date)
	if err != nil || !today.After(since.AddDate(0, staleMonths, 0)) {
		return
	}
	r.Warnings = append(r.Warnings, fmt.Sprintf(
		"%s dates from %s, more than %d months ago; check for a newer one", what, date, staleMonths))
}
