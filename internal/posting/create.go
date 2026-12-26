package posting

import (
	"path/filepath"
	"strings"

	"github.com/lamurian/caddie/internal/availability"
	"github.com/lamurian/caddie/internal/memory"
	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

// draft is a posting about to be written.
type draft struct {
	job      source.Job
	url, ats string
	avail    availability.Result
	secs     Sections
	linked   []LinkedPage
}

// create writes the draft to a free slug and marks the job saved.
func (o Options) create(d draft) (Result, error) {
	job := d.job
	slug := freeSlug(o.Layout, workspace.PostingSlug(job.Title, job.Company))
	review, reviewFile, err := findReview(o.Layout, job.Company)
	if err != nil {
		return Result{}, err
	}
	p := frontmatter(job, slug, d.url, o.Today)
	p.Availability, p.AvailabilityEvidence, p.CheckedAt = d.avail.Status, d.avail.Evidence, o.Today
	p.ATS = firstSet(d.ats, p.ATS)
	content := string(p.Frontmatter()) + "\n" + d.secs.Markdown() + reviewsSection(review, job.Company)
	if linked := linkedSection(d.linked, o.Today); linked != "" {
		content += "\n" + linked
	}
	path := filepath.Join(o.Layout.Dir(workspace.DirPostings), slug+".md")
	if err := writeNew(path, strings.TrimRight(content, "\n")+"\n"); err != nil {
		return Result{}, err
	}
	res := Result{Slug: slug, Path: path, ID: job.ID, Created: true, Review: reviewFile != "",
		Missing: d.secs.Missing(), NotStated: notStatedFields(p), Availability: d.avail.Status, Evidence: d.avail.Evidence, Linked: d.linked}
	if res.Linked == nil {
		res.Linked = []LinkedPage{}
	}
	return res, o.Store.Record(memory.Entry{ID: job.ID, URL: d.url, Title: job.Title,
		Company: job.Company, Status: memory.Saved, At: o.Today})
}
