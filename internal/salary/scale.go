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

// Scale is one pay-scales/<id>.yml file.
type Scale struct {
	ID        string `yaml:"-"`
	Name      string `yaml:"name"`
	Status    string `yaml:"status"`
	Source    string `yaml:"source"`
	Effective string `yaml:"effective"`
	// Checked is the page that was read when nothing is published.
	Checked        string           `yaml:"checked"`
	CheckedOn      string           `yaml:"checked_on"`
	Note           string           `yaml:"note"`
	Currency       string           `yaml:"currency"`
	Period         string           `yaml:"period"`
	Basis          string           `yaml:"basis"`
	AppliesTo      []string         `yaml:"applies_to"`
	Excludes       []string         `yaml:"excludes"`
	EntryStep      *EntryStep       `yaml:"entry_step"`
	Grades         map[string]Grade `yaml:"grades"`
	PostAdjustment *PostAdjustment  `yaml:"post_adjustment"`
	// Stations limits the scale to some duty stations; nil means everywhere.
	Stations *Coverage `yaml:"stations"`
}

// Grade is either a list of steps or a min, optional mid and max.
type Grade struct {
	Steps []float64 `yaml:"steps"`
	// GrossSteps runs parallel to Steps on a net scale, for reference.
	GrossSteps []float64 `yaml:"gross_steps"`
	Min        float64   `yaml:"min"`
	Mid        float64   `yaml:"mid"`
	Max        float64   `yaml:"max"`
}

// EntryStep is the step a new appointee normally gets, counted from 1. It
// cites a source or says that it is an assumption.
type EntryStep struct {
	Step       int    `yaml:"step" json:"step"`
	Source     string `yaml:"source" json:"source,omitempty"`
	Note       string `yaml:"note" json:"note,omitempty"`
	Assumption bool   `yaml:"assumption" json:"assumption"`
}

// PostAdjustment holds the cost-of-living multipliers, in per cent of net base
// salary, by duty station.
type PostAdjustment struct {
	Circular  string `yaml:"circular"`
	Source    string `yaml:"source"`
	Data      string `yaml:"data"`
	Effective string `yaml:"effective"`
	Note      string `yaml:"note"`
	// StationsFile names a file beside the scale that holds Stations.
	StationsFile string             `yaml:"stations_file"`
	Stations     map[string]float64 `yaml:"stations"`
	// Aliases maps another name for a place to a key of Stations.
	Aliases map[string]string `yaml:"aliases"`
	// DutyStationsFile names a file beside the scale that says in which
	// country or area each duty station is.
	DutyStationsFile string `yaml:"duty_stations_file"`
	dutyStations     DutyStations
}
