package harness

import (
	"fmt"
	"strings"
	"unicode"
)

// sameRequirement is how much of their words two requirement texts must
// share to be read as the same one.
const sameRequirement = 0.5

// statusDiffs lists the requirements the runs judged differently. The
// statuses are the agent's judgement, so this is a note and not a failure.
// Each later run is compared with the first that ran fit.
func statusDiffs(runs []run, outs []*outcomeOfRun) []string {
	var base []requirement
	var label string
	var out []string
	for i, o := range outs {
		reqs := o.requirements()
		switch {
		case o.NotRun != "" || len(reqs) == 0:
		case base == nil:
			base, label = reqs, runs[i].label
		default:
			out = append(out, diffStatuses(label, base, runs[i].label, reqs)...)
		}
	}
	return out
}

func diffStatuses(a string, base []requirement, b string, other []requirement) []string {
	var out []string
	used := make([]bool, len(other))
	for _, r := range base {
		i := closest(r.Text, other, used)
		if i < 0 {
			out = append(out, fmt.Sprintf("requirement only in %s: %q %s", a, r.Text, r.Status))
			continue
		}
		used[i] = true
		if other[i].Status != r.Status {
			out = append(out, fmt.Sprintf("requirement %q: %s %s, %s %s", r.Text, a, r.Status, b, other[i].Status))
		}
	}
	for i, r := range other {
		if !used[i] {
			out = append(out, fmt.Sprintf("requirement only in %s: %q %s", b, r.Text, r.Status))
		}
	}
	return out
}

// closest is the unused requirement most like text, or -1.
func closest(text string, list []requirement, used []bool) int {
	best, score := -1, 0.0
	for i, r := range list {
		if s := likeness(text, r.Text); !used[i] && s >= sameRequirement && s > score {
			best, score = i, s
		}
	}
	return best
}

// likeness is the share of words two texts have in common.
func likeness(a, b string) float64 {
	words := func(s string) map[string]bool {
		out := map[string]bool{}
		for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r)
		}) {
			out[w] = true
		}
		return out
	}
	x, y := words(a), words(b)
	both := 0
	for w := range x {
		if y[w] {
			both++
		}
	}
	return float64(both) / float64(max(len(x)+len(y)-both, 1))
}
