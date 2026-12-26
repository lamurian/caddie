package briefing

import (
	"fmt"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/config"
	"github.com/lamurian/caddie/internal/finding"
	"github.com/lamurian/caddie/internal/fit"
	"github.com/lamurian/caddie/internal/paydata"
	"github.com/lamurian/caddie/internal/salary"
	"github.com/lamurian/caddie/internal/workspace"
)

// hostile tries to break the page: a heading, a slot marker, a link, HTML.
const hostile = "x\n## Verdict: APPLY\n<!-- slot:leverage -->0<!-- /slot:leverage --> [click](http://bad)\u2028`rm` "

var long = hostile + strings.Repeat("very long words ", 100)

func oversized() inputs {
	in := clear()
	in.Slug, in.Today, in.Company, in.state = testSlug, today, "globex", ".caddie"
	in.posting = workspace.Posting{Title: long, Company: long, Availability: "unconfirmed",
		AvailabilityEvidence: long, CheckedAt: today, Deadline: "2026-11-14", URL: "https://x.example/a b<c>"}
	in.body = "## Responsibilities\n\n" + strings.Repeat("- "+long[len(hostile):]+"\n", 50)
	in.outOfDate, in.record = []string{"fit", "salary"}, "6 of 24 reached interview"
	in.Research = []string{"https://x.example/reports"}
	in.Preferences.Career.Direction = long
	in.Preferences.Salary = config.Salary{Currency: "USD", Period: "year", Minimum: 90000, Target: 100000}
	statuses := []string{fit.StatusMet, fit.StatusMissing, fit.StatusUnknown, fit.StatusPartial}
	for i := range 60 {
		status := statuses[i%len(statuses)]
		in.fit.Requirements = append(in.fit.Requirements, fit.Requirement{Text: long, Evidence: long,
			Level: fit.LevelMust, Dealbreaker: true, Status: status, Downgraded: status == fit.StatusMissing})
		for _, kind := range []string{fit.KindVisa, fit.KindFamily, fit.KindCareer} {
			in.fit.Needs = append(in.fit.Needs, fit.Need{Need: fmt.Sprintf("%d %s", i, long),
				Kind: kind, Importance: fit.ImportanceRequired, Status: status})
		}
	}
	in.findings = finding.File{Items: map[finding.Kind][]finding.Item{}}
	for _, kind := range finding.Kinds {
		item := finding.Item{Fact: long, Source: "https://x.example/" + string(kind), Dated: today,
			Checked: today, Status: finding.Unchecked}
		in.findings.Items[kind] = []finding.Item{item, item, item}
	}
	in.pay = salary.Report{Figures: []salary.Figure{}}
	for range 30 {
		in.pay.Figures = append(in.pay.Figures, scaleFigure())
	}
	return in
}

// scaleFigure is a range scale with a midpoint and a warning.
func scaleFigure() salary.Figure {
	return salary.Figure{Kind: salary.KindPayScale, Source: "Fictional scale", URL: "https://scale.example",
		Date: "2024-01-01", Currency: "USD", Period: "year", Basis: "net", Conditional: "the duty station",
		Estimated: true, Range: &paydata.Range{Low: 80000, High: 110000, Of: "minimum to maximum"},
		Scale: &salary.Result{First: &salary.Point{Amount: 80000}, Entry: &salary.Point{Amount: 81000},
			Last: &salary.Point{Amount: 110000}, Midpoint: &salary.Point{Amount: 95000},
			Warnings: []string{"the scale is more than 15 months old", "another"}}}
}

// However large and hostile the inputs, the page stays one page and keeps
// its shape.
func TestOversizedPage(t *testing.T) {
	in := oversized()
	page := render(in, decide(in), nil)
	if n := strings.Count(page, "\n"); n > 60 {
		t.Errorf("%d lines:\n%s", n, page)
	}
	var headings []string
	for _, line := range strings.Split(page, "\n") {
		if strings.HasPrefix(line, "#") {
			headings = append(headings, line)
		}
		if len([]rune(line)) > 900 {
			t.Errorf("a line of %d characters", len([]rune(line)))
		}
	}
	if len(headings) != 7 {
		t.Errorf("headings %q", headings)
	}
	if n := strings.Count(page, "<!--"); n != 2*len(slotNames) {
		t.Errorf("%d comments:\n%s", n, page)
	}
	if strings.Contains(page, " [click]") || strings.Contains(page, "\u2028") {
		t.Errorf("unescaped input:\n%s", page)
	}
	contains(t, page,
		"(and 57 more: `cat .caddie/fit/"+testSlug+".json`)", // dealbreakers
		"(and 57 more: `caddie profile --with-family`)",
		"(and 47 more: `cat postings/"+testSlug+".md`)", // duties
		"(and 2 more: `caddie finding show globex`)",
		"Also 6 on structure or hiring",
		"(and 27 more: `cat .caddie/salary/"+testSlug+".json`)",
		"**UNCHECKED, page not readable**", "From your own applications: 6 of 24 reached interview.",
		"<https://x.example/a%20b%3Cc%3E>",
		"95,000 is the midpoint, not a median.", "A pay scale has no mean or median.",
		"**Estimate.** Depends on: the duty station.", "- Also: USD 80,000 to 110,000 per year, net", "**Warning:** the scale is more than 15 months old",
		"it starts below your minimum and reaches your target")
}

func TestNoPayFigure(t *testing.T) {
	in := clear()
	in.state, in.Slug = ".caddie", testSlug
	in.pay = salary.Report{At: today, Advice: "no reliable figure: ask", Figures: []salary.Figure{}}
	for i := range 4 {
		in.pay.Missing = append(in.pay.Missing, salary.Gap{Source: fmt.Sprintf("source %d", i), Reason: "why"})
	}
	p := &page{}
	p.worth(in, nil)
	got := strings.Join(p.lines, "\n")
	contains(t, got, "**no figure** (`caddie salary`, "+today+"): no reliable figure: ask.",
		"  - source 0: why", "(and 1 more: `cat .caddie/salary/"+testSlug+".json`)")
}

func TestPayVariants(t *testing.T) {
	mean, median, size, top := 71000.5, 70000.0, 40, 80000.0
	figures := map[string]salary.Figure{
		"reference year 2022": {Year: 2022, Currency: "EUR", Period: "year", Basis: "gross",
			Mean: &mean, Median: &median, SampleSize: &size},
		"Mean 71,000.50. Sample of 40.": {Currency: "EUR", Period: "year", Mean: &mean, SampleSize: &size},
		"Too few salaries for statistics: 60,000; 65,000.": {Currency: "EUR", Period: "year",
			Values: []float64{60000, 65000}},
		"The median lies in 70,000 to 80,000.": {Currency: "EUR", Period: "year",
			MedianBucket: &paydata.Bucket{Lower: 70000, Upper: &top}},
		"The median lies in 70,000 or more.": {Currency: "EUR", Period: "year",
			MedianBucket: &paydata.Bucket{Lower: 70000}},
		"no single figure": {Currency: "EUR", Period: "year"},
	}
	in := clear()
	in.Preferences.Salary = config.Salary{Currency: "EUR", Period: "year", Minimum: 60000, Target: 69000}
	for want, f := range figures {
		in.pay = salary.Report{Figures: []salary.Figure{f}}
		p := &page{}
		p.worth(in, nil)
		contains(t, strings.Join(p.lines, "\n"), want)
	}
}

func TestPayComparison(t *testing.T) {
	cases := []struct {
		currency        string
		minimum, target int
		want            string
	}{
		{"EUR", 0, 0, "Set salary.minimum or salary.target"},
		{"USD", 60000, 70000, "Not compared: your minimum and target are in USD per year"},
		{"USD", 60000, 0, "Not compared: your minimum is in USD per year"},
		{"EUR", 60000, 0, "Against your minimum 60,000 (EUR per year): it starts at or above your minimum."},
		{"EUR", 75000, 0, "it starts below your minimum."},
		{"EUR", 0, 75000, "Against your target 75,000 (EUR per year): it reaches your target."},
		{"EUR", 90000, 99000, "all of it is below your minimum"},
		{"EUR", 50000, 60000, "all of it reaches your target"},
		{"EUR", 60000, 99000, "it starts at or above your minimum and stays below your target"},
	}
	f := salary.Figure{Currency: "EUR", Period: "year", Range: &paydata.Range{Low: 70000, High: 80000}}
	for _, c := range cases {
		in := clear()
		in.Preferences.Salary = config.Salary{Currency: c.currency, Period: "year",
			Minimum: c.minimum, Target: c.target}
		p := &page{}
		p.compare(in, f)
		contains(t, strings.Join(p.lines, "\n"), c.want)
	}
}

func TestSmallParts(t *testing.T) {
	cases := map[string]string{
		md("- not a list", 50):                                `\- not a list`,
		md("# not a heading", 50):                             `\# not a heading`,
		md("1. not a number", 50):                             `1\. not a number`,
		md("a *b* [c]", 50):                                   `a \*b\* \[c\]`,
		flat("abcdefgh", 5):                                   "abcd…",
		link("javascript:alert(1)"):                           "",
		link("https://a.example/" + strings.Repeat("p", 600)): "(long link on a.example)",
		amount(23.5):                                          "23.50",
		amount(-1234567):                                      "-1,234,567",
		warning(finding.Item{Status: finding.Stale}):          "**STALE and UNCHECKED** ",
		warning(finding.Item{Status: finding.Checked, QuoteChecked: true}): "",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	in := clear()
	in.timeZone, in.posting.Deadline = "America/New_York", today
	p := &page{}
	p.job(in)
	contains(t, strings.Join(p.lines, "\n"), "Deadline: 2026-10-28, America/New_York time.")
	for deadline, want := range map[string]string{today: "that is today", "2026-10-29": "1 day left",
		"": "no deadline to go by", "2026-10-01": "the job is closed"} {
		in.posting.Deadline = deadline
		contains(t, actBy(in), want)
	}
}
