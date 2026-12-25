package salary

import "errors"

// Sentinel errors; callers map them to exit codes.
var (
	// ErrNoScale means there is no scale file of that name.
	ErrNoScale = errors.New("pay scale not found")
	// ErrBadScale means a scale file does not follow the schema.
	ErrBadScale = errors.New("invalid pay scale")
	// ErrUnknownGrade means the scale does not list the grade.
	ErrUnknownGrade = errors.New("grade not on this pay scale")
	// ErrExcluded means the scale does not apply to the contract kind.
	ErrExcluded = errors.New("pay scale does not apply to this contract")
)

// Scale statuses. An empty status means available.
const (
	StatusAvailable   = "available"
	StatusUnavailable = "unavailable"
)

// Bases a scale's figures can have.
const (
	BasisNet   = "net"
	BasisGross = "gross"
)

// Scale is one scale file: <id>.yml as `caddie scales fetch` writes it, or
// the figure-free part of the recipe pay-scales/sources/<id>.yml.
type Scale struct {
	ID        string `yaml:"-"`
	Name      string `yaml:"name"`
	Status    string `yaml:"status,omitempty"`
	Source    string `yaml:"source,omitempty"`
	Effective string `yaml:"effective,omitempty"`
	// FetchedAt is the day the figures were downloaded.
	FetchedAt string `yaml:"fetched_at,omitempty"`
	// Checked is the page that was read when nothing is published.
	Checked        string           `yaml:"checked,omitempty"`
	CheckedOn      string           `yaml:"checked_on,omitempty"`
	Note           string           `yaml:"note,omitempty"`
	Currency       string           `yaml:"currency,omitempty"`
	Period         string           `yaml:"period,omitempty"`
	Basis          string           `yaml:"basis,omitempty"`
	AppliesTo      []string         `yaml:"applies_to,omitempty"`
	Excludes       []string         `yaml:"excludes,omitempty"`
	EntryStep      *EntryStep       `yaml:"entry_step,omitempty"`
	Grades         map[string]Grade `yaml:"grades,omitempty"`
	PostAdjustment *PostAdjustment  `yaml:"post_adjustment,omitempty"`
	// Stations limits the scale to some duty stations; nil means everywhere.
	Stations *Coverage `yaml:"stations,omitempty"`
}

// Grade is either a list of steps or a min, optional mid and max.
type Grade struct {
	Steps []float64 `yaml:"steps,omitempty"`
	// GrossSteps runs parallel to Steps on a net scale, for reference.
	GrossSteps []float64 `yaml:"gross_steps,omitempty"`
	Min        float64   `yaml:"min,omitempty"`
	Mid        float64   `yaml:"mid,omitempty"`
	Max        float64   `yaml:"max,omitempty"`
}

// EntryStep is the step a new appointee normally gets, counted from 1. It
// cites a source or says that it is an assumption.
type EntryStep struct {
	Step       int    `yaml:"step" json:"step"`
	Source     string `yaml:"source,omitempty" json:"source,omitempty"`
	Note       string `yaml:"note,omitempty" json:"note,omitempty"`
	Assumption bool   `yaml:"assumption,omitempty" json:"assumption"`
}

// PostAdjustment holds the cost-of-living multipliers, in per cent of net base
// salary, by duty station.
type PostAdjustment struct {
	Circular  string `yaml:"circular,omitempty"`
	Source    string `yaml:"source,omitempty"`
	Data      string `yaml:"data,omitempty"`
	Effective string `yaml:"effective,omitempty"`
	Note      string `yaml:"note,omitempty"`
	// StationsFile names a file beside the scale that holds Stations.
	StationsFile string             `yaml:"stations_file,omitempty"`
	Stations     map[string]float64 `yaml:"stations,omitempty"`
	// Aliases maps another name for a place to a key of Stations.
	Aliases map[string]string `yaml:"aliases,omitempty"`
	// DutyStationsFile names a file beside the scale that says in which
	// country or area each duty station is.
	DutyStationsFile string `yaml:"duty_stations_file,omitempty"`
	dutyStations     DutyStations
}
