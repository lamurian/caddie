package scales

import (
	"errors"
	"fmt"

	"github.com/lamurian/caddie/internal/salary"
)

// Entry is one scale of `caddie scales list`.
type Entry struct {
	Scale   string `json:"scale"`
	Name    string `json:"name"`
	Fetched bool   `json:"fetched"`
	// Status is "available", or "unavailable" when nothing is published.
	Status    string   `json:"status"`
	Effective string   `json:"effective,omitempty"`
	FetchedAt string   `json:"fetched_at,omitempty"`
	Source    string   `json:"source,omitempty"`
	Warnings  []string `json:"warnings,omitempty"`
}

// List says what is known and what is downloaded of every scale.
func (s Set) List() ([]Entry, error) {
	recipes, err := s.recipes(nil)
	if err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(recipes))
	for _, r := range recipes {
		out = append(out, s.entry(r))
	}
	return out, nil
}

func (s Set) entry(r Recipe) Entry {
	e := Entry{Scale: r.ID, Name: r.Name, Status: salary.StatusAvailable}
	if r.Status == salary.StatusUnavailable {
		e.Status, e.Source = salary.StatusUnavailable, r.Checked
		return e
	}
	got, err := salary.Load(s.Dir, r.ID)
	switch {
	case errors.Is(err, salary.ErrNoScale):
		return e
	case err != nil:
		e.Fetched = true
		e.Warnings = []string{fmt.Sprintf("the file cannot be read, fetch it again: %v", err)}
		return e
	}
	e.Fetched, e.Effective, e.FetchedAt, e.Source = true, got.Effective, got.FetchedAt, got.Source
	if salary.Stale(got.Effective, s.Today) {
		e.Warnings = []string{fmt.Sprintf("the edition of %s is more than 15 months old: run `caddie scales fetch %s`; "+
			"if it stays, look for a newer document (pay-scales/README.md)", got.Effective, r.ID)}
	}
	return e
}

// Downloaded counts the published scales and those of them downloaded.
func (s Set) Downloaded() (have, published int, err error) {
	entries, err := s.List()
	if err != nil {
		return 0, 0, err
	}
	for _, e := range entries {
		if e.Status == salary.StatusAvailable {
			published++
		}
		if e.Fetched {
			have++
		}
	}
	return have, published, nil
}
