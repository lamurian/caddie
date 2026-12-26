package salary

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/lamurian/caddie/internal/paydata"
	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

// Where the pay scales are: the recipes, without figures, are tracked in the
// workspace's RecipeDir; `caddie scales fetch` writes the figures to
// FetchedDir in the state directory, which is never tracked (ADR 0043).
const (
	RecipeDir  = "pay-scales/sources"
	FetchedDir = "pay-scales"
)

// The kinds of source, in the order ADR 0036 consults them.
const (
	KindPosting  = "posting"
	KindPayScale = "pay_scale"
	KindAdverts  = "adverts"
	KindSurvey   = "survey"
)

// noFigure is the advice when no source answers (ADR 0036).
const noFigure = "no reliable figure: ask the employer or recruiter for the pay range"

// ErrInput marks a bad --country or --isco override.
var ErrInput = errors.New("bad salary input")

var (
	countryCode = regexp.MustCompile(`^[A-Z]{2}$`)
	occupation  = regexp.MustCompile(`^(?:OC)?([0-9])[0-9]{0,3}$`)
)

// Input is everything Build reads, so that tests can fake it.
type Input struct {
	Posting   workspace.Posting
	Today     string // YYYY-MM-DD
	ScaleDir  string // the fetched pay scales
	RecipeDir string // the recipes, which say what can be fetched
	// Portals are the configs in portals/; they name the pay scales.
	Portals             []source.Portal
	Client              source.Doer
	AdzunaID, AdzunaKey string
	// Country (ISO 3166-1 alpha-2) and ISCO (ISCO-08 code) replace what
	// Build reads from the location and the title; empty means read it.
	Country, ISCO string
}

// Report is what `caddie salary` prints and saves. Its JSON shape is read by
// `caddie brief`: add keys, do not rename or remove them.
type Report struct {
	Slug string `json:"slug"`
	At   string `json:"at"`
	Job  Job    `json:"job"`
	// Figures are in source order: the first is the one to quote, the others
	// are for comparison. They are never merged. A posting with two grades has
	// a pay scale figure for each, told apart by `grade`.
	Figures []Figure `json:"figures"`
	// Missing are the sources without a figure, and why.
	Missing []Gap  `json:"missing"`
	Advice  string `json:"advice,omitempty"` // set when Figures is empty
}

// Job is what the figures were looked up for.
type Job struct {
	Title    string `json:"title"`
	Company  string `json:"company"`
	Location string `json:"location"`
	Country  string `json:"country"`
	Grade    string `json:"grade"`
	Contract string `json:"contract"`
	Portal   string `json:"portal"` // the portals/ config that was matched
	ISCO     string `json:"isco"`   // ISCO-08 code used for the survey
}

// Figure is what one source says. Absent numbers are not known.
type Figure struct {
	Kind string `json:"kind"`
	// Grade is set on a pay scale figure when the posting states several.
	Grade  string `json:"grade,omitempty"`
	Source string `json:"source"`
	URL    string `json:"url"`
	// Date is when the figure took effect, was saved or was retrieved; Year
	// is a survey's reference year.
	Date     string `json:"date,omitempty"`
	Year     int    `json:"year,omitempty"`
	Currency string `json:"currency"`
	Period   string `json:"period"`
	Basis    string `json:"basis"` // gross, net or unknown
	// Conditional says what the figure depends on.
	Conditional string `json:"conditional,omitempty"`
	Estimated   bool   `json:"estimated"`
	// Caveat says what a pay scale figure leaves out, and Run the command
	// that supplies it.
	Caveat string `json:"caveat,omitempty"`
	Run    string `json:"run,omitempty"`

	SampleSize   *int             `json:"sample_size,omitempty"`
	Range        *paydata.Range   `json:"range,omitempty"`
	Mean         *float64         `json:"mean,omitempty"`
	Median       *float64         `json:"median,omitempty"`
	Values       []float64        `json:"values,omitempty"`
	Buckets      []paydata.Bucket `json:"buckets,omitempty"`
	MedianBucket *paydata.Bucket  `json:"median_bucket,omitempty"`
	// Scale holds the steps and post adjustment of a pay scale figure.
	Scale *Result  `json:"scale,omitempty"`
	Notes []string `json:"notes"`
}

// Gap is a source that gave no figure.
type Gap struct {
	Kind   string `json:"kind"`
	Source string `json:"source"`
	Reason string `json:"reason"`
	URL    string `json:"url,omitempty"`
	// Run is the command that fills the gap, when there is one.
	Run string `json:"run,omitempty"`
}

type builder struct {
	in     Input
	today  time.Time
	portal source.Portal // zero when no config matches
	report Report
	// override is --country, which also places an unsettled duty station.
	override string
	// extendedTerm is set when a scale of the portal names extended-term
	// posts, whose short forms are then read.
	extendedTerm bool
}

// Build asks every source in the order of ADR 0036. A source without a figure,
// including one that could not be fetched, is a gap and not an error. Errors
// are ErrInput and a broken scale file.
func Build(ctx context.Context, in Input) (Report, error) {
	b, err := newBuilder(in)
	if err != nil {
		return Report{}, err
	}
	b.posted()
	if err := b.payScales(); err != nil {
		return Report{}, err
	}
	if err := b.adverts(ctx); err != nil {
		return Report{}, err
	}
	if err := b.survey(ctx); err != nil {
		return Report{}, err
	}
	if len(b.report.Figures) == 0 {
		b.report.Advice = noFigure
	}
	return b.report, nil
}

func newBuilder(in Input) (*builder, error) {
	today, err := time.Parse(time.DateOnly, in.Today)
	if err != nil {
		return nil, fmt.Errorf("%w: today %q is not YYYY-MM-DD", ErrInput, in.Today)
	}
	p := in.Posting
	country := strings.ToUpper(in.Country)
	switch {
	case country == "":
		country = countryOf(p.Location)
	case !countryCode.MatchString(country):
		return nil, fmt.Errorf("%w: --country %q is not a two-letter code", ErrInput, in.Country)
	}
	isco := strings.ToUpper(in.ISCO)
	switch {
	case isco == "":
		isco = iscoOf(p.Title)
	case !occupation.MatchString(isco):
		return nil, fmt.Errorf("%w: --isco %q is not an ISCO-08 code (1 to 4 digits)", ErrInput, in.ISCO)
	}
	portal := portalOf(p, in.Portals)
	return &builder{in: in, today: today, portal: portal, override: strings.ToUpper(in.Country), report: Report{
		Slug: p.Slug, At: in.Today, Figures: []Figure{}, Missing: []Gap{},
		Job: Job{Title: p.Title, Company: p.Company, Location: p.Location, Country: country,
			Grade: p.Grade, Contract: p.Contract, Portal: portal.Org, ISCO: isco},
	}}, nil
}

func (b *builder) add(f Figure) { b.report.Figures = append(b.report.Figures, f) }

// miss records a gap once: two grades of a posting may be refused alike.
func (b *builder) miss(kind, src, reason, url string) {
	b.addGap(Gap{Kind: kind, Source: src, Reason: reason, URL: url})
}

func (b *builder) addGap(gap Gap) {
	if !slices.Contains(b.report.Missing, gap) {
		b.report.Missing = append(b.report.Missing, gap)
	}
}

// now dates the figures paydata retrieves with the same day as the report.
func (b *builder) now() time.Time { return b.today }
