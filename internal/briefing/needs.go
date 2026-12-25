package briefing

import (
	"cmp"
	"slices"
	"strings"

	"github.com/lamurian/caddie/internal/fit"
)

// sponsorshipNeed names the visa need the preferences add on their own.
const sponsorshipNeed = "visa sponsorship"

// item is a dealbreaker or a need, with how much it matters.
type item struct {
	name, status string
	required     bool
}

// dealbreakers are the requirements the fit table marks as such.
func dealbreakers(r fit.Result) []item {
	var out []item
	for _, q := range r.Requirements {
		if q.Dealbreaker {
			out = append(out, item{name: q.Text, status: q.Status, required: true})
		}
	}
	return ranked(out)
}

// needs of one kind: the fit table's, plus what preferences.yml asks for and
// the table left out, which is unknown. A need the preferences require is
// required whatever the table says.
func (in inputs) needs(kind string) []item {
	var out []item
	for _, n := range in.fit.Needs {
		if n.Kind == kind {
			out = append(out, item{name: n.Need, status: n.Status,
				required: n.Importance == fit.ImportanceRequired})
		}
	}
	switch kind {
	case fit.KindVisa:
		out = in.withSponsorship(out)
	case fit.KindFamily:
		out = in.withFamily(out)
	}
	return ranked(out)
}

func (in inputs) withSponsorship(out []item) []item {
	if in.Preferences.Visa.Sponsorship != fit.ImportanceRequired {
		return out
	}
	if len(out) == 0 {
		return []item{{name: sponsorshipNeed, status: fit.StatusUnknown, required: true}}
	}
	if !slices.ContainsFunc(out, func(i item) bool { return i.required }) {
		for i := range out {
			out[i].required = true
		}
	}
	return out
}

// withFamily matches the preferences to the table by their wording.
func (in inputs) withFamily(out []item) []item {
	for _, want := range in.Preferences.Family.Needs {
		required := want.Importance == fit.ImportanceRequired
		i := slices.IndexFunc(out, func(i item) bool { return sameWords(i.name, want.Need) })
		if i < 0 {
			out = append(out, item{name: want.Need, status: fit.StatusUnknown, required: required})
			continue
		}
		out[i].required = out[i].required || required
	}
	return out
}

func sameWords(a, b string) bool {
	return strings.EqualFold(strings.Join(strings.Fields(a), " "), strings.Join(strings.Fields(b), " "))
}

var statusRank = map[string]int{fit.StatusMissing: 0, fit.StatusUnknown: 1,
	fit.StatusPartial: 2, fit.StatusMet: 3}

// ranked puts what needs attention first: required before helpful, then by
// status; ties keep their order.
func ranked(items []item) []item {
	weight := func(i item) int {
		if i.required {
			return statusRank[i.status]
		}
		return len(statusRank) + statusRank[i.status]
	}
	slices.SortStableFunc(items, func(a, b item) int { return cmp.Compare(weight(a), weight(b)) })
	return items
}

// gating are the names of the required items with this status.
func gating(items []item, status string) []string {
	var out []string
	for _, i := range items {
		if i.required && i.status == status {
			out = append(out, flat(i.name, 80))
		}
	}
	return out
}
