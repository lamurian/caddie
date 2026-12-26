package finding

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

// Entry is a finding as the agent states it.
type Entry struct {
	Company, Kind, Fact, Source, Quote, Dated string
}

// Store is where findings are written and how their sources are read.
type Store struct {
	Dir    string // the findings/ directory
	Client source.Doer
	Today  time.Time
	// NoFetch lists domains that are never requested, subdomains included,
	// because their terms forbid automated collection (source.NoFetchDomains).
	NoFetch []string
}

// Added is what Add did.
type Added struct {
	Company   string `json:"company"`
	Path      string `json:"-"`
	Kind      Kind   `json:"kind"`
	Finding   Item   `json:"finding"`
	Refreshed bool   `json:"refreshed"` // the same fact and source existed
	Note      string `json:"note,omitempty"`
}

// Add checks e's quote against its source and stores it. A quote that is
// not on the page stores nothing (ErrQuoteAbsent); a page that cannot be
// read stores the finding as unchecked (ADR 0034). A source in NoFetch is
// not requested and stores nothing (ErrNoFetch).
func (s Store) Add(ctx context.Context, e Entry) (Added, error) {
	kind, item, err := s.validate(e)
	if err != nil {
		return Added{}, err
	}
	path := Path(s.Dir, e.Company)
	if _, err := Load(path, s.Today); err != nil {
		return Added{}, err // do not fetch for a file that cannot be written
	}
	text, unreadable, err := pageText(ctx, source.Guard(s.Client, s.NoFetch), item.Source)
	if err != nil {
		return Added{}, err
	}
	if unreadable == "" && !contains(normalise(text), normaliseQuote(item.Quote)) {
		return Added{}, fmt.Errorf("%w: nothing stored; copy the words from the page as they stand", ErrQuoteAbsent)
	}
	item.stored = Checked
	out := Added{Path: path, Kind: kind}
	if unreadable != "" {
		item.stored = Unchecked
		out.Note = "page not readable: " + unreadable + "; stored as unchecked"
	}
	// Read again after the fetch, to keep what other runs added meanwhile.
	f, err := Load(path, s.Today)
	if err != nil {
		return Added{}, err
	}
	if f.Company == "" {
		f.Company = strings.Join(strings.Fields(e.Company), " ")
	}
	item.assess(kind, s.Today)
	old, found := f.take(item)
	out.Company, out.Refreshed = f.Company, found
	if found && item.stored == Unchecked && old.item.stored == Checked &&
		normaliseQuote(old.item.Quote) == normaliseQuote(item.Quote) {
		out.Kind, out.Finding, out.Refreshed = old.kind, old.item, false
		out.Note = "page not readable: " + unreadable + "; the earlier checked finding is kept as it was"
		return out, nil
	}
	f.Items[kind] = slices.Insert(f.Items[kind], old.indexIn(kind, len(f.Items[kind])), item)
	f.Updated, out.Finding = item.Checked, item
	return out, f.save(path)
}

type place struct {
	item  Item
	kind  Kind
	index int
}

// indexIn keeps a refreshed finding where it was within its kind.
func (p place) indexIn(kind Kind, end int) int {
	if p.kind == kind {
		return p.index
	}
	return end
}

// take removes the finding with the same fact and source, if any.
func (f File) take(item Item) (place, bool) {
	for _, k := range Kinds {
		i := slices.IndexFunc(f.Items[k], func(x Item) bool {
			return x.Source == item.Source && normalise(x.Fact) == normalise(item.Fact)
		})
		if i >= 0 {
			old := place{f.Items[k][i], k, i}
			f.Items[k] = slices.Delete(f.Items[k], i, i+1)
			return old, true
		}
	}
	return place{}, false
}

// validate checks an entry and puts each value on one line.
func (s Store) validate(e Entry) (Kind, Item, error) {
	line := func(v string) string { return strings.Join(strings.Fields(v), " ") }
	item := Item{Fact: line(e.Fact), Source: strings.TrimSpace(e.Source), Quote: line(e.Quote),
		Dated: e.Dated, Checked: s.Today.Format(time.DateOnly)}
	kind, ok := ParseKind(e.Kind)
	u, uerr := url.Parse(item.Source)
	dated, derr := time.Parse(time.DateOnly, item.Dated)
	var problem string
	switch {
	case workspace.Slug(e.Company) == "":
		problem = "the company name has no letters or digits"
	case !ok:
		problem = fmt.Sprintf("kind %q: want funding, stability, news, structure or hiring", e.Kind)
	case item.Fact == "":
		problem = "the fact is empty"
	case uerr != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		u.User != nil || strings.ContainsAny(item.Source, " \t\r\n"):
		problem = "the source must be an http(s) URL without user info or spaces"
	case words(normaliseQuote(item.Quote)) < minQuoteWords:
		problem = fmt.Sprintf("the quote must be at least %d words from the page", minQuoteWords)
	case derr != nil || dated.Format(time.DateOnly) > item.Checked:
		problem = fmt.Sprintf("date %q: want YYYY-MM-DD, not in the future", e.Dated)
	default:
		return kind, item, nil
	}
	return "", Item{}, fmt.Errorf("%w: %s", ErrInput, problem)
}
