package similar

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/source"
)

func run(t *testing.T, o Options) Result {
	t.Helper()
	res, err := Run(context.Background(), "seed", o)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func ids(res Result) []string {
	out := []string{}
	for _, m := range res.Results {
		out = append(out, m.ID)
	}
	return out
}

// The employer's openings come first though others score higher; the saved
// posting and its copy elsewhere are left out; closed ones are counted.
func TestRunOrderDropsSeedAndClosed(t *testing.T) {
	gone, said, far := "https://globex.example.net/gone", "https://globex.example.net/said",
		"https://globex.example.net/far"
	w := &web{pages: map[string]string{
		ownListing: portalFeed(entry{"1", "Data Officer (P-3)", "Geneva", "2026-11-30", ""},
			entry{"2", "Data Analyst", "Geneva", "2026-11-30", ""},
			entry{"3", "Data Officer (P-4)", "Geneva", "2026-10-01", ""}), // past deadline
		ownJob + "2": plainPage,
		boardList: boardFeed(entry{id: "10", title: "Data Officer, P3", location: "Geneva", url: gone},
			entry{id: "11", title: "Senior Data Officer", location: "Geneva", url: said},
			entry{id: "12", title: "Data Officer", location: "Oslo", url: far}),
		said: "<main><p>This position is closed.</p></main>",
		far:  plainPage,
	}}
	res := run(t, options(t, w))
	if got := ids(res); !reflect.DeepEqual(got, []string{"portal:example:2", "greenhouse-board:12"}) {
		t.Errorf("results = %v", got)
	}
	// Closed: the past deadline, the 404 page and the page that says so.
	if res.ClosedDropped != 3 || res.PagesChecked != 4 || res.Seed.Location != "Geneva" {
		t.Errorf("closed %d, pages %d, seed %+v", res.ClosedDropped, res.PagesChecked, res.Seed)
	}
	if a, b := res.Results[0], res.Results[1]; a.Score >= b.Score || a.Availability != "open" {
		t.Errorf("same employer first: %d before %d", a.Score, b.Score)
	}
}

// Another source's copy of the saved posting, or of a job already listed,
// is left out; two vacancies of one source with one title stay two.
func TestRunShowsAJobOnce(t *testing.T) {
	w := &web{pages: map[string]string{
		ownListing: portalFeed(entry{"4", "Data Officer", "Geneva", "", ""},
			entry{"5", "Data Officer", "Geneva", "", ""}),
		boardList: boardFeed(
			entry{id: "1", title: "Data Officer (P 3)", location: "Geneva", url: "https://a.example.net/1"},
			entry{id: "2", title: "Data Officer", location: "Geneva", url: "https://a.example.net/2"},
			entry{id: "3", title: "Data Scientist", location: "Oslo", url: ownJob + "4"}),
	}}
	for _, page := range []string{ownJob + "4", ownJob + "5"} {
		w.pages[page] = plainPage
	}
	o := options(t, w)
	write(t, o.Layout, "portals", "example.yml",
		strings.Replace(portalOfOrg, "Example Health Organization", "Globex", 1))
	res := run(t, o)
	if got, want := ids(res), []string{"portal:example:4", "portal:example:5"}; !reflect.DeepEqual(got, want) {
		t.Errorf("results = %v, want %v", got, want)
	}
}

// Twenty pages are read, best first; the rest stay unconfirmed and say why.
func TestRunPageLimit(t *testing.T) {
	var jobs []entry
	for i := 2; i < 27; i++ {
		jobs = append(jobs, entry{fmt.Sprint(i), fmt.Sprintf("Data Officer %c", 'a'+i), "Geneva", "", ""})
	}
	w := &web{pages: map[string]string{ownListing: portalFeed(jobs...), boardList: boardFeed()}}
	for _, j := range jobs {
		w.pages[ownJob+j.id] = plainPage
	}
	res := run(t, options(t, w))
	if res.PagesChecked != MaxPages || len(res.Results) != 25 || len(w.calls) != MaxPages+2 {
		t.Fatalf("pages %d, results %d, calls %d", res.PagesChecked, len(res.Results), len(w.calls))
	}
	for i, m := range res.Results {
		late := i >= MaxPages
		if late != (m.Availability == "unconfirmed") || late != strings.Contains(m.Evidence, "at most 20 job pages") {
			t.Errorf("result %d: %s, %s", i, m.Availability, m.Evidence)
		}
	}
}

// Skipped sites are named, and no page of a no_fetch one is requested.
func TestRunNeverFetchesBarredSites(t *testing.T) {
	barred := "https://initech.example.net/job/1"
	w := &web{pages: map[string]string{ownListing: portalFeed(),
		boardList: boardFeed(entry{id: "1", title: "Data Officer", url: barred})}}
	o := options(t, w)
	o.Prefs.Sources.Portals = []string{"example", "initech"}
	res := run(t, o)
	if len(res.Results) != 1 || res.Results[0].Availability != "unconfirmed" ||
		!strings.Contains(res.Results[0].Evidence, "initech.example.net forbid") || slices.Contains(w.calls, barred) {
		t.Errorf("results %+v, calls %v", res.Results, w.calls)
	}
	if !strings.Contains(strings.Join(res.Notices, "\n"), "portal:initech: skipped: terms forbid it") {
		t.Errorf("notices %v", res.Notices)
	}
}

// One failing source is a notice, a page that fails to load is said so, and
// only when every source fails is the run an error.
func TestRunFailures(t *testing.T) {
	w := &web{pages: map[string]string{ownListing: portalFeed(entry{"2", "Data Officer", "", "", ""})}}
	res := run(t, options(t, w))
	notices := strings.Join(res.Notices, "\n")
	if !reflect.DeepEqual(ids(res), []string{}) || res.ClosedDropped != 1 ||
		!strings.Contains(notices, "greenhouse-board: skipped: fetch failed") {
		t.Errorf("404 page: %v, closed %d, notices %v", ids(res), res.ClosedDropped, res.Notices)
	}
	res = run(t, options(t, &web{pages: map[string]string{boardList: boardFeed(
		entry{id: "1", title: "Data Officer", url: "not-a-url"})}}))
	if len(res.Results) != 1 || !strings.Contains(res.Results[0].Evidence, "could not be read") {
		t.Errorf("unreadable page: %+v, %v", res.Results, res.Notices)
	}
	_, err := Run(context.Background(), "seed", options(t, &web{}))
	if !errors.Is(err, source.ErrFetch) {
		t.Errorf("every source failed: %v", err)
	}
}

func TestRunNoSeed(t *testing.T) {
	o := options(t, &web{})
	if _, err := Run(context.Background(), "absent", o); !errors.Is(err, ErrNoSeed) {
		t.Errorf("got %v", err)
	}
}

// Job pages go through the same guard as every other request: one on a
// private address is never asked for.
func TestRunGuardsJobPages(t *testing.T) {
	private := "http://127.0.0.1/job"
	w := &web{pages: map[string]string{
		ownListing: portalFeed(),
		boardList:  boardFeed(entry{id: "10", title: "Data Officer", location: "Geneva", url: private}),
		private:    plainPage,
	}}
	res := run(t, options(t, w))
	if len(res.Results) != 1 || slices.Contains(w.calls, private) {
		t.Errorf("results %v, calls %q", ids(res), w.calls)
	}
}
