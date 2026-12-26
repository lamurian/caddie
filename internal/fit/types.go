package fit

import "errors"

var (
	// ErrMalformed marks a fit table, or a saved result, that Caddie
	// cannot use; the message names the file and, for a table, the line.
	ErrMalformed = errors.New("malformed fit data")
	// ErrNotFound marks a posting with no saved fit result.
	ErrNotFound = errors.New("no fit result")
)

// Band is how likely the user is to get through a selection step.
type Band string

// The bands, weakest first.
const (
	Unlikely    Band = "unlikely"
	Stretch     Band = "stretch"
	Competitive Band = "competitive"
	Strong      Band = "strong"
)

// Values of the table's enums.
const (
	LevelMust      = "must"
	LevelDesirable = "desirable"

	StatusMet     = "met"
	StatusPartial = "partial"
	StatusMissing = "missing"
	StatusUnknown = "unknown"

	KindVisa   = "visa"
	KindFamily = "family"
	KindCareer = "career"

	ImportanceRequired = "required"
	ImportanceHelpful  = "helpful"
)

// Origins of accepted evidence.
const (
	OriginHistory = "history"
	OriginAnswer  = "answer"
)

// ConfidenceLow labels the acceptance band: interviews and rivals decide it.
const ConfidenceLow = "low"

// Requirement is one line of the posting. The yaml fields are the agent's
// input; Origin, Downgraded and Reason are added by Evaluate.
type Requirement struct {
	Text        string `yaml:"text" json:"text"`
	Level       string `yaml:"level" json:"level"`
	Dealbreaker bool   `yaml:"dealbreaker" json:"dealbreaker"`
	Status      string `yaml:"status" json:"status"`
	Evidence    string `yaml:"evidence" json:"evidence"`
	Origin      string `yaml:"-" json:"origin,omitempty"`
	Downgraded  bool   `yaml:"-" json:"downgraded"`
	Reason      string `yaml:"-" json:"reason,omitempty"`
}

// Need is a visa, family or career need of the user against this posting.
type Need struct {
	Need       string `yaml:"need" json:"need"`
	Kind       string `yaml:"kind" json:"kind"`
	Importance string `yaml:"importance" json:"importance"`
	Status     string `yaml:"status" json:"status"`
	Source     string `yaml:"source" json:"source"`
}

// Table is the agent's input to `caddie fit`.
type Table struct {
	Requirements []*Requirement `yaml:"requirements"`
	Needs        []*Need        `yaml:"needs"`
}

// Counts sums the requirements of one level. CoveragePercent is rounded
// down, so it never reads as a band the counts did not reach.
type Counts struct {
	Total           int `json:"total"`
	Met             int `json:"met"`
	Partial         int `json:"partial"`
	Missing         int `json:"missing"`
	Unknown         int `json:"unknown"`
	CoveragePercent int `json:"coverage_percent"`
}

// Result is what `caddie fit` prints and saves to .caddie/fit/<slug>.json.
type Result struct {
	Slug                 string        `json:"slug"`
	At                   string        `json:"at"`
	NextRound            Band          `json:"next_round"`
	Acceptance           Band          `json:"acceptance"`
	AcceptanceConfidence string        `json:"acceptance_confidence"`
	Must                 Counts        `json:"must"`
	Desirable            Counts        `json:"desirable"`
	Requirements         []Requirement `json:"requirements"`
	Needs                []Need        `json:"needs"`
	Blockers             []string      `json:"blockers"`
	Unknowns             []string      `json:"unknowns"`
}
