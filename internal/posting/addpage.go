package posting

import (
	"context"
	"fmt"
	"strings"

	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

// PageInput is one page to add: fetched from URL, or, when Pasted, the Text
// the user copied, with the URL it came from if known.
type PageInput struct {
	URL, Text string
	Pasted    bool
}

// AddedPage is what `caddie posting add-page` prints.
type AddedPage struct {
	Slug string     `json:"slug"`
	Path string     `json:"path"`
	Page LinkedPage `json:"page"`
	// Changed is false when the posting already says the same or more.
	Changed      bool `json:"changed"`
	SalaryFilled bool `json:"salary_filled"`
}

// AddPage adds one page to the `## Linked pages` of postings/<slug>.md. A
// URL that does not load changes nothing; a page without readable text is
// recorded as not read. A page read before is replaced, never by a failure.
func AddPage(ctx context.Context, slug string, in PageInput, o Options) (AddedPage, error) {
	o = o.guarded()
	path, data, p, body, err := o.saved(slug)
	if err != nil {
		return AddedPage{}, err
	}
	page, text, err := o.onePage(ctx, in)
	if err != nil {
		return AddedPage{}, err
	}
	linked := splitLinked(string(body))
	heading, at := linked.place(page, text)
	if at >= 0 && page.Status == NotRead && !strings.Contains(linked.entries[at], "- status: "+NotRead) {
		return AddedPage{Slug: slug, Path: path, Page: page}, nil
	}
	others := linked
	if at >= 0 {
		others.entries = append(append([]string{}, linked.entries[:at]...), linked.entries[at+1:]...)
	}
	if page.Status != NotRead {
		page.add(text, newLineSet(others.join()))
	}
	pages := []LinkedPage{page}
	job := source.Job{SalaryMin: p.SalaryMin}
	fillSalary(&job, len(source.StatedSalaries(postingText(body))) > 0, pages)
	out := AddedPage{Slug: slug, Path: path, Page: pages[0], SalaryFilled: job.SalaryMin != p.SalaryMin}
	if at >= 0 {
		linked.entries[at] = out.Page.entry(heading, o.Today)
	} else {
		linked.entries = append(linked.entries, out.Page.entry(heading, o.Today))
	}
	front := data[:len(data)-len(body)]
	content := append(append([]byte{}, front...), linked.join()...)
	if out.SalaryFilled {
		content, err = workspace.SetSalary(path, content, job.SalaryMin, job.SalaryMax,
			job.SalaryCurrency, job.SalaryPeriod)
		if err != nil {
			return AddedPage{}, err
		}
	}
	out.Changed = string(content) != string(data)
	if !out.Changed {
		return out, nil
	}
	return out, writeFileAtomic(path, content)
}

// onePage reads the page asked for.
func (o Options) onePage(ctx context.Context, in PageInput) (LinkedPage, string, error) {
	if in.Pasted {
		text, err := cleanText(in.Text)
		return LinkedPage{URL: in.URL, Status: Pasted}, text, err
	}
	page := LinkedPage{URL: in.URL, Status: Fetched}
	err := source.CheckURL(in.URL, source.NoFetchDomains(o.Portals))
	var text, reason string
	if err == nil {
		text, reason, err = o.read(ctx, in.URL)
	}
	if err != nil {
		return page, "", fmt.Errorf("%w: open the page and paste its text with "+
			"`caddie posting add-page <slug> --text <file> --url <url>`", err)
	}
	if reason != "" {
		page.Status, page.Reason = NotRead, reason
	}
	return page, text, nil
}

// place names the page's entry and finds the one it replaces, or -1. Pasted
// text without a URL replaces only the entry holding the same first line.
func (s section) place(p LinkedPage, text string) (heading string, at int) {
	if p.URL != "" {
		return p.URL, s.find(p.URL)
	}
	first, _, _ := strings.Cut(text, "\n")
	quoted := "\n> " + strings.Join(strings.Fields(first), " ") + "\n"
	for n := 1; ; n++ {
		heading = pastedKey
		if n > 1 {
			heading = fmt.Sprintf("%s %d", pastedKey, n)
		}
		at = s.find(heading)
		if at < 0 || strings.Contains(s.entries[at]+"\n", quoted) {
			return heading, at
		}
	}
}
