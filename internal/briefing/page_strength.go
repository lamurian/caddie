package briefing

import (
	"cmp"
	"slices"

	"github.com/lamurian/caddie/internal/fit"
)

const (
	maxMatches = 3
	maxGaps    = 3
)

func (p *page) strength(in inputs) {
	r := in.fit
	p.heading("How strong am I?")
	p.add("- Next round: **%s** (%d%% of %d must requirements covered; `caddie fit`, %s).",
		r.NextRound, r.Must.CoveragePercent, r.Must.Total, md(r.At, 10))
	p.add("- Acceptance: **%s**, low confidence: interviews and rival applicants decide it.", r.Acceptance)
	if in.record != "" {
		p.add("- From your own applications: %s.", in.record)
	}
	file := "cat " + in.state + "/fit/" + in.Slug + ".json"
	matches, gaps := split(r.Requirements)
	if len(matches) == 0 {
		p.add("- Matches: none shown by history/.")
	}
	for _, q := range matches[:min(maxMatches, len(matches))] {
		p.add("- Match: %s (history: “%s”)", md(q.Text, 90), md(q.Evidence, 80))
	}
	if len(matches) > 0 {
		p.extend(more(len(matches), maxMatches, file))
	}
	if len(gaps) == 0 {
		p.add("- Gaps: none in the fit table.")
		return
	}
	for _, q := range gaps[:min(maxGaps, len(gaps))] {
		note := ""
		if q.Downgraded {
			note = " (claimed, but history/ does not show it)"
		}
		p.add("- Gap, **%s** (%s): %s%s", q.Status, q.Level, md(q.Text, 90), note)
	}
	p.extend(more(len(gaps), maxGaps, file))
}

// split parts the requirements into matches and gaps, the `must` ones first;
// gaps go from missing over unknown to partial.
func split(all []fit.Requirement) (matches, gaps []fit.Requirement) {
	sorted := slices.Clone(all)
	weight := func(q fit.Requirement) int {
		w := statusRank[q.Status]
		if q.Level != fit.LevelMust {
			w += len(statusRank)
		}
		return w
	}
	slices.SortStableFunc(sorted, func(a, b fit.Requirement) int { return cmp.Compare(weight(a), weight(b)) })
	for _, q := range sorted {
		if q.Status == fit.StatusMet {
			matches = append(matches, q)
		} else {
			gaps = append(gaps, q)
		}
	}
	return matches, gaps
}
