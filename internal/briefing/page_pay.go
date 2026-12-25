package briefing

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/lamurian/caddie/internal/config"
	"github.com/lamurian/caddie/internal/salary"
)

const (
	maxOthers = 2
	maxGapsOf = 3
)

func (p *page) worth(in inputs, texts map[string]string) {
	p.heading("What is it worth?")
	file := "cat " + in.state + "/salary/" + in.Slug + ".json"
	in.pay.Missing = p.notDownloaded(in.pay.Missing)
	if figures := in.pay.Figures; len(figures) == 0 {
		p.noPay(in.pay, file)
	} else {
		p.pay(figures[0], file, in.Slug)
		others := figures[1:min(1+maxOthers, len(figures))]
		p.compare(in, quoted(figures[0], others)...)
		for _, f := range others {
			p.add("- Also%s: %s (%s, %s).%s %s %s", gradeLabel(f), headline(f), md(f.Source, 60), dated(f),
				netBaseOnly(f), link(f.URL), doubts(f, file))
		}
		p.extend(more(len(figures)-1, maxOthers, file))
	}
	p.add("- Top leverage (agent's note): %s", slot("leverage", texts))
}

// notDownloaded says which official scales are still to be downloaded, on
// lines of their own so that no other gap hides them, and returns the rest.
func (p *page) notDownloaded(gaps []salary.Gap) []salary.Gap {
	var rest []salary.Gap
	for _, g := range gaps {
		if g.Run == "" {
			rest = append(rest, g)
			continue
		}
		p.add("- %s: the official scale for this employer is known but not downloaded, run `%s`.",
			md(g.Source, 60), strings.ReplaceAll(flat(g.Run, 80), "`", ""))
	}
	return rest
}

// noPay says why there is no figure.
func (p *page) noPay(r salary.Report, file string) {
	p.add("- Pay: **no figure** (`caddie salary`, %s): %s.", md(r.At, 10), md(r.Advice, 120))
	for _, g := range r.Missing[:min(maxGapsOf, len(r.Missing))] {
		p.add("  - %s: %s", md(g.Source, 60), md(g.Reason, 140))
	}
	p.extend(more(len(r.Missing), maxGapsOf, file))
}

// pay shows the figure to quote: what, from where, and what it depends on.
func (p *page) pay(f salary.Figure, file, slug string) {
	p.add("- Pay%s: **%s**.%s", gradeLabel(f), headline(f), baseOnlyLabel(f, slug))
	of := ""
	if f.Range != nil {
		of = " Range: " + md(f.Range.Of, 100) + "."
	}
	p.add("  Source: %s, %s. %s%s", md(f.Source, 80), dated(f), cmp.Or(link(f.URL), "No address."), of)
	if detail := details(f); detail != "" {
		p.add("  %s", detail)
	}
	if doubt := doubts(f, file); doubt != "" {
		p.add("  %s", doubt)
	}
}

// baseOnlyLabel says on the pay line what a pay scale figure leaves out, and
// the command that supplies it.
func baseOnlyLabel(f salary.Figure, slug string) string {
	label := md(f.Caveat, 160)
	if label == "" {
		return ""
	}
	first, rest := []rune(label)[0], string([]rune(label)[1:])
	return fmt.Sprintf(" **%s%s.** Run `caddie salary %s --country <cc>`.", strings.ToUpper(string(first)), rest, slug)
}

func netBaseOnly(f salary.Figure) string {
	if f.Caveat == "" {
		return ""
	}
	return " Net base only."
}

// gradeLabel names the grade of a figure for a posting that states several.
func gradeLabel(f salary.Figure) string {
	if f.Grade == "" {
		return ""
	}
	return ", grade " + md(f.Grade, 12)
}

// quoted are the figures to hold against the user's own: the first, and with
// a first that is one grade of several, the other grades' figures too.
func quoted(first salary.Figure, others []salary.Figure) []salary.Figure {
	out := []salary.Figure{first}
	for _, f := range others {
		if first.Grade != "" && f.Grade != "" {
			out = append(out, f)
		}
	}
	return out
}

// headline is the figure with its currency, period and basis.
func headline(f salary.Figure) string {
	value := "no single figure"
	switch {
	case f.Range != nil:
		value = spread(f.Range.Low, f.Range.High)
	case f.Median != nil:
		value = "median " + amount(*f.Median)
	case f.Mean != nil:
		value = "mean " + amount(*f.Mean)
	case len(f.Values) > 0:
		value = spread(slices.Min(f.Values), slices.Max(f.Values))
	}
	basis := f.Basis
	if basis != "gross" && basis != "net" {
		basis = "gross or net not stated"
	}
	return fmt.Sprintf("%s %s per %s, %s", md(f.Currency, 12), value, md(f.Period, 12), md(basis, 30))
}

func dated(f salary.Figure) string {
	if f.Year != 0 {
		return "reference year " + strconv.Itoa(f.Year)
	}
	return md(cmp.Or(f.Date, "not dated"), 12)
}

// details are the steps or statistics a source has; none are worked out here.
func details(f salary.Figure) string {
	var out []string
	if s := f.Scale; s != nil && s.First != nil && s.Last != nil {
		entry := ""
		if s.Entry != nil {
			entry = ", usual entry " + amount(s.Entry.Amount)
		}
		out = append(out, fmt.Sprintf("Base: first %s%s, last %s. A pay scale has no mean or median.",
			amount(s.First.Amount), entry, amount(s.Last.Amount)))
		if s.Midpoint != nil {
			out = append(out, amount(s.Midpoint.Amount)+" is the midpoint, not a median.")
		}
	}
	if f.Median != nil {
		out = append(out, "Median "+amount(*f.Median)+".")
	}
	if f.Mean != nil {
		out = append(out, "Mean "+amount(*f.Mean)+".")
	}
	if b := f.MedianBucket; b != nil {
		upper := " or more"
		if b.Upper != nil {
			upper = " to " + amount(*b.Upper)
		}
		out = append(out, "The median lies in "+amount(b.Lower)+upper+".")
	}
	return strings.Join(append(out, sample(f)...), " ")
}

func sample(f salary.Figure) []string {
	if len(f.Values) > 0 {
		var values []string
		for _, v := range f.Values[:min(9, len(f.Values))] {
			values = append(values, amount(v))
		}
		return []string{"Too few salaries for statistics: " + strings.Join(values, "; ") + "."}
	}
	if f.SampleSize != nil {
		return []string{fmt.Sprintf("Sample of %d.", *f.SampleSize)}
	}
	return nil
}

// doubts are what makes the figure less than certain.
func doubts(f salary.Figure, file string) string {
	var out []string
	if f.Estimated {
		out = append(out, "**Estimate.**")
	}
	if f.Kind == salary.KindSurvey {
		out = append(out, "Broad survey figure: context only.")
	}
	if f.Conditional != "" {
		out = append(out, "Depends on: "+md(f.Conditional, 120)+".")
	}
	if s := f.Scale; s != nil && len(s.Warnings) > 0 {
		out = append(out, "**Warning:** "+md(s.Warnings[0], 120)+more(len(s.Warnings), 1, file))
	}
	return strings.Join(out, " ")
}

// compare places the quoted figures against the user's minimum and target,
// on one line and without converting currency or period.
func (p *page) compare(in inputs, figures ...salary.Figure) {
	s := in.Preferences.Salary
	mine := fmt.Sprintf("%s per %s", md(cmp.Or(s.Currency, "no currency"), 12), md(s.Period, 12))
	if s.Minimum == 0 || s.Target == 0 {
		p.add("- Set salary.minimum and salary.target in preferences.yml to compare.")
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
		p.add("- Against your minimum %s and target %s (%s): %s. Your figures do not say gross or net.",
			amount(float64(s.Minimum)), amount(float64(s.Target)), mine, strings.Join(placed, "; "))
	case !single(figures[0]):
		p.add("- Not compared with your minimum and target: there is no single figure.")
	default:
		p.add("- Not compared: your minimum and target are in %s, this figure is not. Convert it yourself.", mine)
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

func position(low, high, minimum, target float64) string {
	switch {
	case high < minimum:
		return "all of it is below your minimum"
	case low >= target:
		return "all of it reaches your target"
	}
	from := "it starts at or above your minimum"
	if low < minimum {
		from = "it starts below your minimum"
	}
	if high >= target {
		return from + " and reaches your target"
	}
	return from + " and stays below your target"
}
