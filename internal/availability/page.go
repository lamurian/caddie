package availability

import (
	"context"
	"net/http"

	"github.com/lamurian/caddie/internal/source"
)

// Page is one posting page as it was just fetched.
type Page struct {
	URL    string
	Gone   int // 404 or 410: the page no longer exists, Detail is empty
	Detail source.Detail
	Portal *source.Portal // the portals/ config whose job pages include URL
}

// Look fetches the posting at rawURL. A 404 or 410 is an answer, not an
// error; any other failure is one (source.ErrFetch).
func Look(ctx context.Context, c source.Doer, portals []source.Portal, rawURL string) (Page, error) {
	p := Page{URL: rawURL}
	if portal, _, ok := source.PortalFor(portals, rawURL); ok {
		p.Portal = &portal
	}
	d, err := source.FetchPosting(ctx, c, p.Portal, rawURL)
	if code := source.Status(err); code == http.StatusNotFound || code == http.StatusGone {
		p.Gone = code
		return p, nil
	}
	if err != nil {
		return p, err
	}
	// A portal's time zone applies to its pages as to its listing (ADR 0029).
	if p.Portal != nil && p.Portal.DeadlineTZ != "" && d.ValidThrough != "" {
		d.Job.Deadline = p.Portal.ReadDeadline(d.ValidThrough)
	}
	p.Detail = d
	return p, nil
}

// board is the board whose API the page was read through, or "".
func (p Page) board() string {
	if s := source.SourceOf(source.ID(p.URL)); s == source.Greenhouse || s == source.Lever {
		return s
	}
	return ""
}

// Assess answers for job, read from this page. A portal job whose page does
// not settle it is looked up in the portal's listing before a deadline
// recorded earlier (known) may close it. When the listing cannot be read,
// the page's own answer comes with the error.
func (p Page) Assess(ctx context.Context, c source.Doer, job source.Job, known, today string) (Result, error) {
	in := Input{Job: job, Page: &p, Today: today}
	var note string
	var err error
	if p.Portal != nil && Assess(in).Status == Unconfirmed {
		var entry source.Job
		if entry, note, err = p.lookup(ctx, c); note == "" {
			// Without a deadline of its own, the entry keeps the page's.
			entry.Deadline = firstSet(entry.Deadline, job.Deadline)
			return Assess(Input{Job: entry, Listed: true, Known: known, Today: today}), nil
		}
	}
	in.Known = known
	res := Assess(in)
	if res.Status == Unconfirmed {
		res.Evidence += note
	}
	return res, err
}

// lookup finds the page's job in its portal's current listing. A note says
// why there is no entry; it is "" when there is one.
func (p Page) lookup(ctx context.Context, c source.Doer) (source.Job, string, error) {
	name := p.Portal.Name
	if reason, skipped := p.Portal.Skip(); skipped {
		return source.Job{}, "; the " + name + " listing is not read (" + reason + ")", nil
	}
	_, id, _ := source.PortalFor([]source.Portal{*p.Portal}, p.URL)
	entry, found, err := p.Portal.Listed(ctx, c, id, p.URL)
	switch {
	case err != nil:
		return source.Job{}, "; the " + name + " listing could not be read", err
	case !found:
		return source.Job{}, "; not in the " + name + " listing", nil
	}
	return entry, "", nil
}
