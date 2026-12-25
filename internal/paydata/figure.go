package paydata

import (
	"errors"
	"slices"
	"time"
)

var (
	// ErrNotConfigured means the source needs keys the user has not set.
	ErrNotConfigured = errors.New("source not configured")
	// ErrInput marks a country, occupation code or query the source cannot take.
	ErrInput = errors.New("invalid pay query")
	// ErrNoData means the source answered but holds no figure for the query.
	ErrNoData = errors.New("no pay figure")
)

// MinSample is the smallest sample that gets statistics (ADR 0036).
const MinSample = 10

// Bases a figure can be stated on.
const (
	Gross   = "gross"
	Unknown = "unknown"
)

// Figure is one source's answer. A nil field means the source does not have
// it, which is not the same as zero.
type Figure struct {
	Source    string `json:"source"`
	URL       string `json:"url"`            // public, never holds a key
	Retrieved string `json:"retrieved"`      // YYYY-MM-DD
	Year      int    `json:"year,omitempty"` // reference year of a survey
	Country   string `json:"country"`
	Location  string `json:"location,omitempty"`
	Currency  string `json:"currency"`
	Period    string `json:"period"`
	Basis     string `json:"basis"`     // gross|net|unknown
	Estimated bool   `json:"estimated"` // the figures are, or may include, estimates

	SampleSize *int     `json:"sample_size,omitempty"`
	Range      *Range   `json:"range,omitempty"`
	Mean       *float64 `json:"mean,omitempty"`
	Median     *float64 `json:"median,omitempty"`

	Values       []float64 `json:"values,omitempty"`        // samples under MinSample
	Buckets      []Bucket  `json:"buckets,omitempty"`       // histogram only
	MedianBucket *Bucket   `json:"median_bucket,omitempty"` // where the median lies

	Notes []string `json:"notes"`
}

// Range is a low and a high value; Of says what they are.
type Range struct {
	Low  float64 `json:"low"`
	High float64 `json:"high"`
	Of   string  `json:"of"`
}

// Bucket counts salaries from Lower up to Upper; the top one has no Upper.
type Bucket struct {
	Lower float64  `json:"lower"`
	Upper *float64 `json:"upper,omitempty"`
	Count int      `json:"count"`
}

// today formats now (time.Now when nil) as a date.
func today(now func() time.Time) string {
	if now == nil {
		now = time.Now
	}
	return now().Format(time.DateOnly)
}

// summarise adds the sample to f: the values themselves when there are fewer
// than MinSample of them, else range, mean and median.
func (f *Figure) summarise(values []float64) {
	v := slices.Clone(values)
	slices.Sort(v)
	n := len(v)
	f.SampleSize = &n
	if n < MinSample {
		f.Values = v
		f.Notes = append(f.Notes, "fewer than 10 salaries: values only, no statistics")
		return
	}
	sum := 0.0
	for _, x := range v {
		sum += x
	}
	mean, median := sum/float64(n), (v[(n-1)/2]+v[n/2])/2
	f.Mean, f.Median = &mean, &median
	f.Range = &Range{Low: v[0], High: v[n-1], Of: "lowest to highest value in the sample"}
}
