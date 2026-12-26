package briefing

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/lamurian/caddie/internal/config"
	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

// ErrSlot refuses to rewrite a page whose slots it cannot keep, or whose
// slot text it cannot accept (exit 7). The page is left as it is.
var ErrSlot = errors.New("briefing slot refused")

// Options is everything Run reads.
type Options struct {
	Layout      workspace.Layout
	Slug        string // of a posting in postings/
	Today       string // YYYY-MM-DD
	Preferences config.Preferences
	// Portals are the configs in portals/; one may name the deadline's zone.
	Portals []source.Portal
	// Company is the slug of the employer's findings file, "" when the
	// company name gives none; Research are its official pages.
	Company  string
	Research []string
}

// Result is what `caddie brief` prints: enough to report without reading
// the page.
type Result struct {
	Slug string `json:"slug"`
	Path string `json:"path"`
	At   string `json:"at"`
	Decision
	NextRound  string   `json:"next_round"`
	Acceptance string   `json:"acceptance"`
	OutOfDate  []string `json:"out_of_date"`
	EmptySlots []string `json:"empty_slots"`
}

// Run writes the briefing of a posting and says what it decided. Text the
// agent has put in a slot of an earlier page is kept. A missing fit result
// or salary report wraps fit.ErrNotFound or salary.ErrNotFound and names the
// command that makes it.
func Run(o Options) (Result, error) {
	in, err := load(o)
	if err != nil {
		return Result{}, err
	}
	rel := workspace.DirBriefings + "/" + o.Slug + ".md"
	path := filepath.Join(o.Layout.Dir(workspace.DirBriefings), o.Slug+".md")
	decision := decide(in)
	blank := render(in, decision, nil)
	// What the user told Caddie counts too, shown on the page or not.
	own := fmt.Sprintf("%d %d %d", o.Preferences.Salary.Minimum, o.Preferences.Salary.Target,
		o.Preferences.Family.MaxTravelPercent)
	slots, err := keptSlots(path, rel, known(append(in.raw, []byte(blank), []byte(own))...))
	if err != nil {
		return Result{}, err
	}
	res := Result{Slug: o.Slug, Path: rel, At: o.Today, Decision: decision,
		NextRound: string(in.fit.NextRound), Acceptance: string(in.fit.Acceptance),
		OutOfDate: in.outOfDate, EmptySlots: []string{}}
	for _, name := range slotNames {
		if slots[name] == "" {
			res.EmptySlots = append(res.EmptySlots, name)
		}
	}
	return res, write(path, render(in, decision, slots))
}

// keptSlots reads the slot texts of the page already at path; none when there
// is no page yet.
func keptSlots(path, rel string, facts map[string]bool) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return readSlots(rel, string(data), facts)
}

// write replaces path in one step. The page holds family matters, so only
// the user may read it.
func write(path, page string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path+".tmp", []byte(page), 0o600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}
