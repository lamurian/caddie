package briefing

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/lamurian/caddie/internal/finding"
	"github.com/lamurian/caddie/internal/fit"
)

const (
	maxDuties = 3
	maxCareer = 2
)

func (p *page) wantIt(in inputs, texts map[string]string) {
	p.heading("Do I want it?")
	p.duties(in)
	direction := in.Preferences.Career.Direction
	if direction == "" {
		direction = "not set in preferences.yml"
	}
	p.add("- Your direction: %s", md(direction, 120))
	p.careerNeeds(in)
	p.add("- How it moves you there (agent's note): %s", slot("career", texts))
	p.employerLines(in)
}

func (p *page) duties(in inputs) {
	duties := section(in.body, "Responsibilities")
	file := "cat postings/" + in.Slug + ".md"
	if len(duties) == 0 {
		p.add("- Duties: the posting has no separate list: `%s`", file)
		return
	}
	for _, d := range duties[:min(maxDuties, len(duties))] {
		p.add("- Duty: %s", md(d, 110))
	}
	p.extend(more(len(duties), maxDuties, file))
}

func (p *page) careerNeeds(in inputs) {
	needs := in.needs(fit.KindCareer)
	if len(needs) == 0 {
		return
	}
	var parts []string
	for _, n := range needs[:min(maxCareer, len(needs))] {
		parts = append(parts, fmt.Sprintf("**%s**: %s", n.status, md(n.name, 50)))
	}
	p.add("- Career needs: %s%s", strings.Join(parts, "; "),
		more(len(needs), maxCareer, "cat "+in.state+"/fit/"+in.Slug+".json"))
}

// shownKinds are the findings the page shows; the rest are only counted.
var shownKinds = []finding.Kind{finding.Funding, finding.Stability, finding.News}

// employerLines gives the newest finding of each shown kind, with its source
// and dates, or the command that records one.
func (p *page) employerLines(in inputs) {
	if in.Company == "" {
		p.add("- Employer: the company name gives no findings file.")
		return
	}
	show := "caddie finding show " + in.Company
	research := ""
	if len(in.Research) > 0 {
		research = " Start at " + link(in.Research[0])
	}
	for _, kind := range shownKinds {
		title := strings.ToUpper(string(kind[:1])) + string(kind[1:])
		items := newest(in.findings.Items[kind])
		if len(items) == 0 {
			p.add("- %s: not researched yet: `caddie finding add %s --kind %s --source <url> --date <date> --quote \"…\" \"<fact>\"`%s",
				title, in.Company, kind, research)
			research = ""
			continue
		}
		i := items[0]
		p.add("- %s: %s%s Source %s, dated %s, checked %s.%s", title, warning(i), md(i.Fact, 140),
			link(i.Source), md(i.Dated, 10), md(i.Checked, 10), more(len(items), 1, show))
	}
	others := len(in.findings.Items[finding.Structure]) + len(in.findings.Items[finding.Hiring])
	if others > 0 {
		p.extend(fmt.Sprintf(" Also %d on structure or hiring: `%s`", others, show))
	}
}

// warning labels a finding that must not be taken as checked today.
func warning(i finding.Item) string {
	switch {
	case i.Status == finding.Stale && !i.QuoteChecked:
		return "**STALE and UNCHECKED** "
	case i.Status == finding.Stale:
		return "**STALE, check again** "
	case i.Status == finding.Unchecked:
		return "**UNCHECKED, page not readable** "
	}
	return ""
}

// newest orders findings by the date of the fact, the latest first.
func newest(items []finding.Item) []finding.Item {
	out := slices.Clone(items)
	slices.SortStableFunc(out, func(a, b finding.Item) int {
		return cmp.Or(cmp.Compare(b.Dated, a.Dated), cmp.Compare(a.Fact, b.Fact))
	})
	return out
}
