package posting

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/lamurian/caddie/internal/availability"
	"github.com/lamurian/caddie/internal/memory"
	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

// ErrNoPosting means the URL did not lead to a recognisable job posting
// (exit code 5 in the CLI).
var ErrNoPosting = errors.New("no job posting found")

const pasteAdvice = "open the page and paste its text with `caddie posting save --text <file> --url <url>`"

// Options carries everything Save touches, so tests can fake it.
type Options struct {
	Layout workspace.Layout
	Store  memory.Store
	Client source.Doer
	Today  string // YYYY-MM-DD, written as saved_at and in seen.jsonl
	// Portals are the configs in portals/; a URL one of them matches is
	// saved with that portal's source, ID, company and ats (ADR 0019).
	Portals []source.Portal
	// Force saves a posting even when it is closed.
	Force bool
	// PDF reads linked PDFs; nil lists them as not read.
	PDF PDFText
}

// Result is what `caddie posting save` prints.
type Result struct {
	Slug    string   `json:"slug"`
	Path    string   `json:"path"`
	ID      string   `json:"id"`
	Created bool     `json:"created"`
	Review  bool     `json:"review"`
	Missing []string `json:"missing_sections"`
	// NotStated are the fields the posting leaves empty: nothing stated
	// them, or they could not be read. None is guessed.
	NotStated []string `json:"missing_fields"`
	// What the posting file says, so also set for one saved earlier.
	Availability string `json:"availability"`
	Evidence     string `json:"availability_evidence"`
	// Linked are the pages read, or not, for a posting just created.
	Linked []LinkedPage `json:"linked_pages"`
}

// Save fetches the posting at rawURL and writes postings/<slug>.md with
// status saved and its availability, copying reviews/<company>.md into
// ## Reviews and what its relevant links add into ## Linked pages, then
// marks the job saved in seen.jsonl. A closed job is refused unless o.Force
// (ErrClosed). Saving a URL that is already saved (in postings/, applied/
// or manual/) rewrites nothing and returns that slug.
func Save(ctx context.Context, rawURL string, o Options) (Result, error) {
	o = o.guarded()
	portal, portalID, isPortal := source.PortalFor(o.Portals, rawURL)
	if res, p, ok := findByURL(o.Layout, rawURL); ok {
		return o.again(res, p, firstSet(portalID, source.ID(rawURL)), rawURL)
	}
	page, err := o.look(ctx, rawURL, pasteAdvice)
	if err != nil {
		return Result{}, err
	}
	if page.Gone != 0 {
		return Result{}, gone(page, o.Today)
	}
	d := page.Detail
	fetchedTitle := d.Job.Title
	if isPortal {
		fromPortal(&d.Job, portal, portalID)
	}
	job, err := o.merge(d.Job, rawURL)
	if err != nil {
		return Result{}, err
	}
	avail, err := o.assess(ctx, page, job)
	if err != nil {
		return Result{}, err
	}
	if d.Unreadable() {
		return Result{}, fmt.Errorf("%w at %s: the page could not be read (it may need JavaScript, or the job "+
			"may be gone): %s", ErrNoPosting, rawURL, pasteAdvice)
	}
	if job.Title == "" {
		return Result{}, fmt.Errorf("%w at %s: the page states no job title", ErrNoPosting, rawURL)
	}
	// The listing may state a deadline the page does not.
	job.Deadline = firstSet(job.Deadline, avail.Deadline)
	secs := Extract(d.HTML, job.Title, fetchedTitle)
	if isPortal {
		job.Location = portal.Expand(job.Location, source.Text(d.HTML))
	}
	own := secs.Markdown()
	linked := o.follow(ctx, d.Links, rawURL, newLineSet(own))
	fillSalary(&job, len(source.StatedSalaries(own)) > 0, linked)
	dr := draft{job: job, url: rawURL, avail: avail, secs: secs, linked: linked}
	if isPortal {
		dr.ats = portal.ATS
	}
	return o.create(dr)
}

// guarded is o with its client refusing private addresses and the sites
// whose terms forbid automated collection.
func (o Options) guarded() Options {
	o.Client = source.Guard(o.Client, source.NoFetchDomains(o.Portals))
	return o
}

// look fetches a URL given by the user. advice says what to do instead on a
// site that must not be requested.
func (o Options) look(ctx context.Context, rawURL, advice string) (availability.Page, error) {
	page := availability.Page{}
	err := source.CheckURL(rawURL, source.NoFetchDomains(o.Portals))
	if err == nil {
		page, err = availability.Look(ctx, o.Client, o.Portals, rawURL)
	}
	if errors.Is(err, source.ErrNoFetch) {
		err = fmt.Errorf("%w: not requested: %s", err, advice)
	}
	if errors.Is(err, source.ErrFetch) {
		err = fmt.Errorf("%w: the page could not be read: %s", err, advice)
	}
	return page, err
}

// again reports a URL that is already saved as p and marks it saved.
func (o Options) again(res Result, p workspace.Posting, id, rawURL string) (Result, error) {
	j, err := o.merge(source.Job{ID: id, Title: p.Title, Company: p.Company}, rawURL)
	if err != nil {
		return Result{}, err
	}
	res.ID, res.Availability, res.Evidence = j.ID, p.Availability, p.AvailabilityEvidence
	res.NotStated = notStatedFields(p)
	return res, o.Store.Record(memory.Entry{ID: j.ID, URL: rawURL, Title: p.Title,
		Company: p.Company, Status: memory.Saved, At: o.Today})
}

// merge completes the fetched job with what the last search or seen.jsonl
// knows about the URL. A remembered ID, source, title and company win, so
// the posting matches what the agent showed the user.
func (o Options) merge(j source.Job, rawURL string) (source.Job, error) {
	if rawURL == "" {
		return j, nil // nothing to recognise a pasted posting by
	}
	known, ok, err := o.Store.RecallURL(rawURL)
	if err != nil {
		return j, err
	}
	if !ok {
		log, err := o.Store.Log()
		if err != nil {
			return j, err
		}
		e, found := log.ByURL(rawURL)
		if !found {
			return j, nil
		}
		known = source.Job{ID: e.ID, Title: e.Title, Company: e.Company}
		known.Source = source.SourceOf(e.ID)
	}
	j.ID, j.Source = firstSet(known.ID, j.ID), firstSet(known.Source, j.Source)
	j.Title, j.Company = firstSet(known.Title, j.Title), firstSet(known.Company, j.Company)
	j.Location, j.WorkMode = firstSet(j.Location, known.Location), firstSet(j.WorkMode, known.WorkMode)
	j.Deadline = firstSet(j.Deadline, known.Deadline)
	j.Contract, j.Grade = firstSet(j.Contract, known.Contract), firstSet(j.Grade, known.Grade)
	if j.SalaryMin == 0 && known.SalaryMin > 0 {
		j.SalaryMin, j.SalaryMax, j.SalaryCurrency, j.SalaryPeriod =
			known.SalaryMin, known.SalaryMax, known.SalaryCurrency, known.SalaryPeriod
	}
	return j, nil
}

// fromPortal marks a job fetched from portal p's page as that portal's,
// with the organisation as company unless the page names one other than
// its own host.
func fromPortal(j *source.Job, p source.Portal, id string) {
	j.ID, j.Source = id, p.SourceName()
	host := ""
	if u, err := url.Parse(j.URL); err == nil {
		host = strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	}
	if j.Company == "" || strings.EqualFold(j.Company, host) {
		j.Company = p.Name
	}
}

func firstSet(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// atsHosts maps an applicant tracking system's host suffix to its name.
var atsHosts = [][2]string{{"greenhouse.io", "greenhouse"}, {"lever.co", "lever"},
	{"myworkdayjobs.com", "workday"}, {"smartrecruiters.com", "smartrecruiters"},
	{"ashbyhq.com", "ashby"}, {"recruitee.com", "recruitee"}, {"personio.de", "personio"},
	{"personio.com", "personio"}, {"teamtailor.com", "teamtailor"}, {"workable.com", "workable"}}

func frontmatter(j source.Job, slug, rawURL, today string) workspace.Posting {
	p := workspace.Posting{
		Slug: slug, Title: j.Title, Company: j.Company, URL: rawURL, Source: j.Source,
		Location: j.Location, WorkMode: j.WorkMode, SalaryMin: j.SalaryMin, SalaryMax: j.SalaryMax,
		SalaryCurrency: j.SalaryCurrency, SalaryPeriod: j.SalaryPeriod, Deadline: j.Deadline,
		Status: workspace.StatusSaved, SavedAt: today, Contract: j.Contract,
		Grade: firstSet(j.Grade, source.TitleGrade(j.Title)),
	}
	if u, err := url.Parse(rawURL); err == nil {
		p.ATSHost = strings.ToLower(u.Hostname())
		for _, a := range atsHosts {
			if p.ATSHost == a[0] || strings.HasSuffix(p.ATSHost, "."+a[0]) {
				p.ATS = a[1]
			}
		}
	}
	return p
}

// notStatedFields names the fields of p that are empty.
func notStatedFields(p workspace.Posting) []string {
	out := []string{}
	for _, f := range [][2]string{{"location", p.Location}, {"grade", p.Grade},
		{"contract", p.Contract}, {"deadline", p.Deadline}} {
		if f[1] == "" {
			out = append(out, f[0])
		}
	}
	return out
}

// writeNew creates path, failing rather than overwriting an existing file.
func writeNew(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(content); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
