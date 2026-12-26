package similar

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/lamurian/caddie/internal/config"
	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

// Options carries everything Run touches, so tests can fake it.
type Options struct {
	Layout workspace.Layout
	Prefs  config.Preferences
	Keys   source.Keys
	Client source.Doer
	Today  string          // YYYY-MM-DD, what deadlines are compared with
	Seen   map[string]bool // job IDs to hide; nil shows everything
	Limit  int             // 0 means no limit
}

// Result is what `caddie similar` prints.
type Result struct {
	Slug          string   `json:"slug"`
	Seed          Seed     `json:"seed"`
	Results       []*Match `json:"results"`
	ClosedDropped int      `json:"closed_dropped"`
	HiddenSeen    int      `json:"hidden_seen"`
	PagesChecked  int      `json:"pages_checked"`
	Notices       []string `json:"notices"`
}

// Jobs are the results as their sources gave them, for the search memory.
func (r Result) Jobs() []source.Job {
	jobs := make([]source.Job, len(r.Results))
	for i, m := range r.Results {
		jobs[i] = m.Job
	}
	return jobs
}

// Run finds openings similar to the saved posting slug.
func Run(ctx context.Context, slug string, o Options) (Result, error) {
	seed, err := ReadSeed(o.Layout, slug)
	if err != nil {
		return Result{}, err
	}
	portals, err := source.LoadAllPortals(o.Layout.Dir(workspace.DirPortals))
	if err != nil {
		return Result{}, err
	}
	// No listing or page, nor a redirect from one, may lead to a private
	// address or to a site whose terms forbid automated collection.
	noFetch := source.NoFetchDomains(portals)
	o.Client = source.Guard(o.Client, noFetch)
	all, notices, err := gather(ctx, seed, findEmployer(seed, portals, o), o)
	if err != nil {
		return Result{}, err
	}
	if len(seed.Skills) == 0 {
		notices = append(notices, "skills not scored: the saved posting states no requirement keywords")
	}
	id := seed.id(portals)
	seed.fill(all, id)
	p := &picker{seed: seed, seedID: id, o: o, taken: map[string]bool{},
		postings: map[string][]*Match{}}
	for _, f := range all {
		p.add(f)
	}
	c := &checker{o: o, portals: portals, noFetch: noFetch}
	order(p.out) // the best are read first
	matches := c.check(ctx, seed, p.out)
	order(matches)
	if o.Limit > 0 && len(matches) > o.Limit {
		matches = matches[:o.Limit]
	}
	return Result{Slug: slug, Seed: seed, Results: matches, ClosedDropped: c.closed, HiddenSeen: p.hidden,
		PagesChecked: c.pages, Notices: append([]string{}, notices...)}, nil
}

// order puts the same employer first, then the higher score; ties go by
// title, company, URL and ID, so equal data always prints alike.
func order(matches []*Match) {
	rank := func(m *Match) int {
		if m.SameEmployer {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(matches, func(a, b *Match) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(b.Score, a.Score),
			strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title)),
			strings.Compare(a.Company, b.Company), strings.Compare(a.URL, b.URL), strings.Compare(a.ID, b.ID))
	})
}
