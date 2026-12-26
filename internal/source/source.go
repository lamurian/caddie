package source

import (
	"context"
	"errors"
	"strings"
)

// ErrFetch marks a network or upstream failure (exit code 8 in the CLI).
var ErrFetch = errors.New("fetch failed")

// Source names, as used in Job IDs.
const (
	Adzuna     = "adzuna"
	Remotive   = "remotive"
	Arbeitnow  = "arbeitnow"
	Greenhouse = "greenhouse-board"
	Lever      = "lever-board"

	// PortalFamily names every organisation portal; one portal's source
	// name is "portal:<org>" (ADR 0019).
	PortalFamily = "portal"
)

// Names lists every board source in the order they are queried.
var Names = []string{Adzuna, Remotive, Arbeitnow, Greenhouse, Lever}

// Job is one posting normalised from any source. ID is "<source>:<native
// id>" (ADR 0016). Optional fields are omitted when the source has no value.
type Job struct {
	ID             string `json:"id"`
	Source         string `json:"source"`
	Title          string `json:"title"`
	Company        string `json:"company"`
	URL            string `json:"url"`
	Location       string `json:"location,omitempty"`
	WorkMode       string `json:"work_mode,omitempty"`
	SalaryMin      int    `json:"salary_min,omitempty"`
	SalaryMax      int    `json:"salary_max,omitempty"`
	SalaryCurrency string `json:"salary_currency,omitempty"`
	SalaryPeriod   string `json:"salary_period,omitempty"`
	Deadline       string `json:"deadline,omitempty"`
	Contract       string `json:"contract,omitempty"` // as the source states it
	Grade          string `json:"grade,omitempty"`
	Posted         string `json:"posted,omitempty"`
	Summary        string `json:"summary,omitempty"`
}

// Source is one job board. Search returns the jobs matching any of terms
// (all jobs when terms is empty), normalised to Job. A source with several
// boards may return jobs together with a *partial error listing the boards
// it skipped.
type Source interface {
	Name() string
	Search(ctx context.Context, terms []string) ([]Job, error)
}

// matches reports whether any term occurs in the texts (case-insensitive).
// Sources without a server-side search use it; no terms matches everything.
func matches(terms []string, texts ...string) bool {
	if len(terms) == 0 {
		return true
	}
	hay := strings.ToLower(strings.Join(texts, " "))
	for _, t := range terms {
		if t != "" && strings.Contains(hay, strings.ToLower(t)) {
			return true
		}
	}
	return false
}
