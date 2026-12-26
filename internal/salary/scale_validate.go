package salary

import (
	"slices"
	"strings"
	"time"
)

func (s *Scale) validate() error {
	if s.Name == "" {
		return bad("name is required")
	}
	switch s.Status {
	case StatusUnavailable:
		return s.validateUnavailable()
	case "", StatusAvailable:
		s.Status = StatusAvailable
	default:
		return bad("status %q is not available or unavailable", s.Status)
	}
	checks := []func() error{
		s.validateHeader, s.validateContracts, s.validateGrades,
		s.validateEntryStep, s.validatePostAdjustment, s.validateStations,
	}
	for _, check := range checks {
		if err := check(); err != nil {
			return err
		}
	}
	return nil
}

func (s *Scale) validateUnavailable() error {
	if !isURL(s.Checked) || s.Note == "" {
		return bad("an unavailable scale needs a checked page and a note")
	}
	if len(s.Grades) > 0 || s.PostAdjustment != nil || s.EntryStep != nil {
		return bad("an unavailable scale must not hold figures")
	}
	if s.CheckedOn != "" && !isDate(s.CheckedOn) {
		return bad("checked_on must be YYYY-MM-DD")
	}
	return nil
}

func (s *Scale) validateHeader() error {
	switch {
	case !isURL(s.Source):
		return bad("source must be an https URL")
	case !isDate(s.Effective):
		return bad("effective must be YYYY-MM-DD")
	case s.Currency == "":
		return bad("currency is required")
	case !slices.Contains([]string{"year", "month", "hour"}, s.Period):
		return bad("period must be year, month or hour")
	case s.Basis != BasisNet && s.Basis != BasisGross:
		return bad("basis must be net or gross")
	}
	return nil
}

func (s *Scale) validateContracts() error {
	if len(s.AppliesTo) == 0 {
		return bad("applies_to is required")
	}
	for _, kind := range s.AppliesTo {
		if s.Excluded(kind) {
			return bad("%q is in both applies_to and excludes", kind)
		}
	}
	return nil
}

func (s *Scale) validateEntryStep() error {
	e := s.EntryStep
	if e == nil {
		return nil
	}
	if !isURL(e.Source) && (!e.Assumption || e.Note == "") {
		return bad("entry_step needs a source, or assumption: true with a note")
	}
	for name, g := range s.Grades {
		if e.Step < 1 || e.Step > len(g.Steps) {
			return bad("entry_step %d is not a step of grade %s", e.Step, name)
		}
	}
	return nil
}

func (s *Scale) validatePostAdjustment() error {
	pa := s.PostAdjustment
	if pa == nil {
		return nil
	}
	if s.Basis != BasisNet {
		return bad("post_adjustment applies to a net scale only")
	}
	if !isURL(pa.Source) || !isDate(pa.Effective) {
		return bad("post_adjustment needs its own source URL and effective date")
	}
	if len(pa.Stations) == 0 {
		return bad("post_adjustment lists no stations")
	}
	_, err := pa.index()
	return err
}

func isURL(s string) bool { return strings.HasPrefix(s, "https://") }

func isDate(s string) bool {
	_, err := time.Parse(time.DateOnly, s)
	return err == nil
}
