package briefing

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/lamurian/caddie/internal/config"
	"github.com/lamurian/caddie/internal/salary"
)

// compare places the quoted figures against the user's minimum and target,
// on one line and without converting currency or period.
func (p *page) compare(in inputs, figures ...salary.Figure) {
	s := in.Preferences.Salary
	mine := fmt.Sprintf("%s per %s", md(cmp.Or(s.Currency, "no currency"), 12), md(s.Period, 12))
	if s.Minimum == 0 && s.Target == 0 {
		p.add("- Set salary.minimum or salary.target in preferences.yml to compare.")
		return
	}
	var placed []string
	compared := false
	for _, f := range figures {
		place, ok := placeOf(s, f)
		compared = compared || ok
		if f.Caveat != "" {
			place += " (net base only, take-home is higher)"
		}
		if f.Grade != "" {
			place = "grade " + md(f.Grade, 12) + ", " + place
		}
		placed = append(placed, place)
	}
	switch {
	case compared:
		p.add("- Against your %s (%s): %s. Your figures do not say gross or net.",
			goals(s, true), mine, strings.Join(placed, "; "))
	case !single(figures[0]):
		p.add("- Not compared with your %s: there is no single figure.", goals(s, false))
	default:
		p.add("- Not compared: your %s in %s, this figure is not. Convert it yourself.",
			goals(s, false)+verb(s), mine)
	}
}

// placeOf says where a figure lies, or why it cannot be said.
func placeOf(s config.Salary, f salary.Figure) (string, bool) {
	low, high, ok := bounds(f)
	switch {
	case !ok:
		return "not compared, no single figure", false
	case !strings.EqualFold(s.Currency, f.Currency) || s.Period != f.Period:
		return "not compared, another currency or period", false
	}
	return position(low, high, float64(s.Minimum), float64(s.Target)), true
}

func single(f salary.Figure) bool {
	_, _, ok := bounds(f)
	return ok
}

func bounds(f salary.Figure) (low, high float64, ok bool) {
	switch {
	case f.Range != nil:
		return f.Range.Low, f.Range.High, true
	case f.Median != nil:
		return *f.Median, *f.Median, true
	case f.Mean != nil:
		return *f.Mean, *f.Mean, true
	}
	return 0, 0, false
}

// position places a range against the minimum and target; one of them may
// be 0, which means not set.
func position(low, high, minimum, target float64) string {
	switch {
	case high < minimum:
		return "all of it is below your minimum"
	case target > 0 && low >= target:
		return "all of it reaches your target"
	case target == 0:
		return startsAt(low, minimum)
	}
	end := "stays below your target"
	if high >= target {
		end = "reaches your target"
	}
	if minimum == 0 {
		return "it " + end
	}
	return startsAt(low, minimum) + " and " + end
}

func startsAt(low, minimum float64) string {
	if low < minimum {
		return "it starts below your minimum"
	}
	return "it starts at or above your minimum"
}

// goals names the figures the user has set; amounts adds their values.
func goals(s config.Salary, amounts bool) string {
	var out []string
	add := func(name string, n int) {
		if n == 0 {
			return
		}
		if amounts {
			name += " " + amount(float64(n))
		}
		out = append(out, name)
	}
	add("minimum", s.Minimum)
	add("target", s.Target)
	return strings.Join(out, " and ")
}

func verb(s config.Salary) string {
	if s.Minimum > 0 && s.Target > 0 {
		return " are"
	}
	return " is"
}
