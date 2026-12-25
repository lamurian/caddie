package posting

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/lamurian/caddie/internal/availability"
	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

// ErrClosed means a closed posting was not saved (exit code 7 in the CLI).
var ErrClosed = errors.New("posting is closed")

// Checked is what `caddie posting check` prints.
type Checked struct {
	Slug         string `json:"slug"`
	Path         string `json:"path"`
	Availability string `json:"availability"`
	Evidence     string `json:"availability_evidence"`
	CheckedAt    string `json:"checked_at"`
}

// assess answers for a freshly fetched page about to be saved. A listing
// that cannot be read leaves the page's own answer, which says so.
func (o Options) assess(ctx context.Context, page availability.Page, job source.Job) (availability.Result, error) {
	res, err := page.Assess(ctx, o.Client, job, "", o.Today)
	if err != nil && !errors.Is(err, source.ErrFetch) {
		return res, err
	}
	if res.Status == availability.Closed && !o.Force {
		return res, fmt.Errorf("%w: %s (--force saves it anyway)", ErrClosed, res.Evidence)
	}
	return res, nil
}

// gone refuses a page that no longer exists: there is nothing to force.
func gone(page availability.Page, today string) error {
	res := availability.Assess(availability.Input{Page: &page, Today: today})
	return fmt.Errorf("%w: %s; --force cannot save a page that does not exist", ErrClosed, res.Evidence)
}

// Check re-reads the posting postings/<slug>.md came from and updates only
// availability, availability_evidence and checked_at. On a fetch failure
// (source.ErrFetch) nothing is written.
func Check(ctx context.Context, slug string, o Options) (Checked, error) {
	path := filepath.Join(o.Layout.Dir(workspace.DirPostings), slug+".md")
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Checked{}, fmt.Errorf("%w: no %s.md in postings/", ErrNoPosting, slug)
	}
	if err != nil {
		return Checked{}, err
	}
	p, _, err := workspace.ParsePosting(path, data)
	if err != nil {
		return Checked{}, err
	}
	res, err := o.recheck(ctx, p)
	if err != nil {
		return Checked{}, err
	}
	out, err := workspace.SetAvailability(path, data, res.Status, res.Evidence, o.Today)
	if err != nil {
		return Checked{}, err
	}
	return Checked{Slug: slug, Path: path, Availability: res.Status, Evidence: res.Evidence,
		CheckedAt: o.Today}, writeFileAtomic(path, out)
}

// recheck answers for a saved posting. Its recorded deadline can only close
// it; one without a URL has nothing else to read.
func (o Options) recheck(ctx context.Context, p workspace.Posting) (availability.Result, error) {
	job := source.Job{Source: p.Source, Title: p.Title, Company: p.Company, URL: p.URL}
	if p.URL == "" {
		return availability.Assess(availability.Input{Job: job, Known: p.Deadline, Today: o.Today}), nil
	}
	page, err := availability.Look(ctx, o.Client, o.Portals, p.URL)
	if err != nil {
		return availability.Result{}, err
	}
	job.Deadline = page.Detail.Job.Deadline
	return page.Assess(ctx, o.Client, job, p.Deadline, o.Today)
}
