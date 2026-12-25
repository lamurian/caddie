package finding

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/lamurian/caddie/internal/workspace"
)

var (
	// ErrMalformed marks a findings file that breaks PRD §12.9 (exit 4).
	ErrMalformed = errors.New("malformed findings")
	// ErrInput marks a finding that lacks a value or has a bad one (exit 2).
	ErrInput = errors.New("bad finding")
	// ErrQuoteAbsent refuses a quote that is not on its page (exit 7).
	ErrQuoteAbsent = errors.New("quote not on the page")
	// ErrRefused refuses a source on a private address (exit 7).
	ErrRefused = errors.New("address refused")
	// ErrNoFetch refuses a source on a site whose terms forbid automated
	// collection (exit 7).
	ErrNoFetch = errors.New("the site's terms forbid automated collection")
)

// Kind is what a finding is about.
type Kind string

// The kinds, in the order the file lists them.
const (
	Funding   Kind = "funding"
	Stability Kind = "stability"
	News      Kind = "news"
	Structure Kind = "structure"
	Hiring    Kind = "hiring"
)

// Kinds lists every kind in file order.
var Kinds = []Kind{Funding, Stability, News, Structure, Hiring}

// maxAgeDays is how long a check stays fresh, counted from the checked date.
func (k Kind) maxAgeDays() int {
	if k == News || k == Hiring {
		return 30
	}
	return 180
}

// Status says how far a finding can be relied on.
type Status string

// Checked: the quote was on the page. Unchecked: the page could not be read.
// Stale: the check is too old, computed on read.
const (
	Checked   Status = "checked"
	Unchecked Status = "unchecked"
	Stale     Status = "stale"
)

// Item is one fact with its source.
type Item struct {
	Fact    string `json:"fact"`
	Source  string `json:"source"`
	Quote   string `json:"quote"`
	Dated   string `json:"dated"`   // when the source published or stated it
	Checked string `json:"checked"` // when caddie last tried the page
	Status  Status `json:"status"`
	// QuoteChecked stays visible when Status is stale.
	QuoteChecked bool `json:"quote_checked"`

	stored Status // the status written in the file
}

// File is the content of one findings file. Items has every kind, possibly
// with no entries.
type File struct {
	Company string          `json:"company"`
	Updated string          `json:"updated,omitempty"`
	Items   map[Kind][]Item `json:"findings"`
}

// Missing lists the kinds with no finding at all.
func (f File) Missing() []Kind {
	out := []Kind{}
	for _, k := range Kinds {
		if len(f.Items[k]) == 0 {
			out = append(out, k)
		}
	}
	return out
}

func emptyFile() File {
	f := File{Items: map[Kind][]Item{}}
	for _, k := range Kinds {
		f.Items[k] = []Item{}
	}
	return f
}

// Path is the findings file of a company (name or slug) in dir.
func Path(dir, company string) string {
	return filepath.Join(dir, workspace.Slug(company)+".md")
}

// Load reads a findings file and computes each status as of today. A missing
// file is an empty result, not an error.
func Load(path string, today time.Time) (File, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return emptyFile(), nil
	}
	if err != nil {
		return File{}, err
	}
	f, err := parse(path, string(data))
	if err != nil {
		return File{}, err
	}
	for kind, items := range f.Items {
		for i := range items {
			items[i].assess(kind, today)
		}
	}
	return f, nil
}

// assess sets the computed status of an item read or about to be written.
func (i *Item) assess(kind Kind, today time.Time) {
	i.Status, i.QuoteChecked = i.stored, i.stored != Unchecked
	checked, err := time.Parse(time.DateOnly, i.Checked)
	if err != nil {
		return
	}
	y, m, d := today.Date()
	age := time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Sub(checked)
	if age > time.Duration(kind.maxAgeDays())*24*time.Hour {
		i.Status = Stale
	}
}

// ParseKind reads a --kind value.
func ParseKind(s string) (Kind, bool) {
	return Kind(s), slices.Contains(Kinds, Kind(s))
}
