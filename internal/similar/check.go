package similar

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/lamurian/caddie/internal/availability"
	"github.com/lamurian/caddie/internal/source"
)

// MaxPages is how many job pages one run reads (PRD §6.6).
const MaxPages = 20

// checker says whether each match is open. Every match was just read from
// its source's listing.
type checker struct {
	o       Options
	portals []source.Portal
	noFetch []string // domains whose terms forbid automated collection
	pages   int
	closed  int
}

// check answers for matches, best first, and drops the closed ones. What a
// page adds to the text can raise the match's score.
func (c *checker) check(ctx context.Context, s Seed, matches []*Match) []*Match {
	open := []*Match{}
	for _, m := range matches {
		res := c.listed(m, nil)
		if res.Status != availability.Closed {
			res = c.read(ctx, s, m, res)
		}
		if res.Status == availability.Closed {
			c.closed++
			continue
		}
		m.Availability, m.Evidence = res.Status, res.Evidence
		if m.Deadline == "" {
			m.Deadline = res.Deadline
		}
		open = append(open, m)
	}
	return open
}

func (c *checker) listed(m *Match, page *availability.Page) availability.Result {
	return availability.Assess(availability.Input{Job: m.Job, Page: page, Listed: true, Today: c.o.Today})
}

// read fetches the match's page within the limit and answers again. Without
// a page, a job stays unconfirmed; one that could not be read keeps what its
// listing says, and says so.
func (c *checker) read(ctx context.Context, s Seed, m *Match, listing availability.Result) availability.Result {
	unread := func(why string) availability.Result {
		return availability.Result{Status: availability.Unconfirmed, Deadline: listing.Deadline, Evidence: why}
	}
	if d, barred := c.barred(m.URL); barred {
		return unread("not checked: the terms of " + d + " forbid automated collection")
	}
	if c.pages >= MaxPages {
		return unread(fmt.Sprintf("not checked: a run reads at most %d job pages", MaxPages))
	}
	c.pages++
	page, err := availability.Look(ctx, c.o.Client, c.portals, m.URL)
	if err != nil {
		why := "fetch failed"
		if code := source.Status(err); code != 0 {
			why = fmt.Sprintf("HTTP %d", code)
		}
		listing.Evidence += "; its page could not be read (" + why + ")"
		return listing
	}
	if m.Deadline == "" {
		m.Deadline = page.Detail.Job.Deadline
	}
	if m.Grade == "" {
		m.Grade = normalGrade(page.Detail.Job.Grade)
	}
	m.score(s, source.Text(page.Detail.HTML))
	return c.listed(m, &page)
}

func (c *checker) barred(raw string) (string, bool) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", false
	}
	host := strings.ToLower(u.Hostname())
	i := slices.IndexFunc(c.noFetch, func(d string) bool { return host == d || strings.HasSuffix(host, "."+d) })
	if i < 0 {
		return "", false
	}
	return c.noFetch[i], true
}
