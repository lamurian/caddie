package briefing

import (
	"fmt"
	"strings"

	"github.com/lamurian/caddie/internal/availability"
	"github.com/lamurian/caddie/internal/fit"
	"github.com/lamurian/caddie/internal/workspace"
)

// page collects the lines of a briefing. Every list on it is capped, so the
// whole stays within 60 lines whatever the inputs hold.
type page struct{ lines []string }

func (p *page) add(format string, args ...any) {
	p.lines = append(p.lines, strings.TrimRight(fmt.Sprintf(format, args...), " "))
}

func (p *page) heading(title string) {
	p.lines = append(p.lines, "", "## "+title)
}

// extend appends to the last line.
func (p *page) extend(s string) { p.lines[len(p.lines)-1] += s }

var verdictWords = map[string]string{Apply: "APPLY", AskFirst: "ASK FIRST", Skip: "SKIP"}

var ruleWords = map[string]string{
	RuleClosed: "the job is closed", RuleDealbreakerMissing: "a dealbreaker is missing",
	RuleUnlikely: "the next round is unlikely", RuleDealbreakerUnknown: "a dealbreaker is not known",
	RuleVisaUnknown: "the visa need is not known", RuleFamilyUnknown: "a family need is not known",
	RuleUnconfirmed: "not confirmed open", RuleNone: "no rule stands against it",
}

// render builds the page; texts are the agent's slot texts.
func render(in inputs, d Decision, texts map[string]string) string {
	p := &page{}
	p.header(in, d)
	p.job(in)
	p.canTake(in)
	p.wantIt(in, texts)
	p.strength(in)
	p.worth(in, texts)
	p.next(in, d, texts)
	return strings.Join(p.lines, "\n") + "\n"
}

func (p *page) header(in inputs, d Decision) {
	p.add("# Briefing: %s at %s", md(in.posting.Title, 80), md(in.posting.Company, 50))
	p.add("")
	p.add("**Verdict: %s.** %s", verdictWords[d.Verdict], markup.Replace(d.Reason))
	p.add("")
	p.add("- Rule that decided: %s.", ruleWords[d.Rule])
	if len(d.AlsoApplies) > 0 {
		var also []string
		for _, id := range d.AlsoApplies {
			also = append(also, ruleWords[id])
		}
		p.extend(" Also true: " + strings.Join(also, "; ") + ".")
	}
	p.extend(fmt.Sprintf(" You can overrule it. Briefed %s.", in.Today))
	p.stale(in)
}

// commands rerun what made each saved result.
var commands = map[string]string{"fit": "caddie fit %s --table -", "salary": "caddie salary %s"}

func (p *page) stale(in inputs) {
	if len(in.outOfDate) == 0 {
		return
	}
	var run []string
	for _, r := range in.outOfDate {
		run = append(run, "`"+fmt.Sprintf(commands[r], in.Slug)+"`")
	}
	p.add("- **Out of date:** the posting changed after %s ran. Run %s again.",
		strings.Join(in.outOfDate, " and "), strings.Join(run, " and "))
}

var openWords = map[string]string{availability.Open: "yes", availability.Closed: "no",
	availability.Unconfirmed: "not confirmed"}

func (p *page) job(in inputs) {
	j := in.posting
	p.heading("The job")
	status, why := in.opening()
	checked := ""
	if j.CheckedAt != "" {
		checked = " Checked " + md(j.CheckedAt, 10) + "."
	}
	p.add("- Open: **%s**: %s.%s %s", openWords[status], md(strings.TrimRight(why, "."), 120),
		checked, link(j.URL))
	switch {
	case j.Deadline == "":
		p.add("- Deadline: not stated.")
	case in.timeZone == "":
		p.add("- Deadline: %s; the time zone is not stated.", md(j.Deadline, 10))
	default:
		p.add("- Deadline: %s, %s time.", md(j.Deadline, 10), md(in.timeZone, 40))
	}
	left := leftOut(in)
	if left == "" {
		left = "none of the points Caddie checks"
	}
	p.add("- The posting leaves out: %s.", left)
}

// leftOut lists what the posting does not state.
func leftOut(in inputs) string {
	j := in.posting
	var out []string
	for _, f := range []struct {
		name   string
		absent bool
	}{
		{"pay", j.SalaryMin == 0 && j.SalaryMax == 0}, {"deadline", j.Deadline == ""},
		{"location", j.Location == ""}, {"work mode", j.WorkMode == ""},
		{"contract", j.Contract == ""}, {"grade", j.Grade == ""},
		{"duties", len(section(in.body, "Responsibilities")) == 0},
		{"requirements", len(section(in.body, "Requirements")) == 0},
		{"benefits", len(section(in.body, "Perks and benefits")) == 0},
	} {
		if f.absent {
			out = append(out, f.name)
		}
	}
	return strings.Join(out, ", ")
}

// section is the text of a `## name` part of a posting: its list items, or
// its paragraphs when it has no list.
func section(body, name string) []string {
	var items, paras []string
	inside := false
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r", ""), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "## ") {
			inside = line == "## "+name
			continue
		}
		if !inside || line == "" || line == workspace.NotStated || strings.HasPrefix(line, "**") {
			continue
		}
		if text, ok := strings.CutPrefix(line, "- "); ok {
			items = append(items, strings.TrimPrefix(text, `\`))
		} else {
			paras = append(paras, strings.TrimPrefix(line, `\`))
		}
	}
	if len(items) > 0 {
		return items
	}
	return paras
}

const (
	maxDeals  = 3
	maxVisa   = 2
	maxFamily = 3
)

func (p *page) canTake(in inputs) {
	p.heading("Can I take it?")
	p.items("Dealbreaker", dealbreakers(in.fit), maxDeals, "cat "+in.state+"/fit/"+in.Slug+".json",
		"Dealbreakers: the fit table marks none.")
	sponsorship := map[string]string{"required": "you need sponsorship", "helpful": "sponsorship would help",
		"not_needed": "you need no sponsorship", "": "you have not said whether you need sponsorship"}
	p.items("Visa", in.needs(fit.KindVisa), maxVisa, "cat "+in.state+"/fit/"+in.Slug+".json",
		"Visa: "+sponsorship[in.Preferences.Visa.Sponsorship]+"; the fit table lists no visa need.")
	p.items("Family", in.needs(fit.KindFamily), maxFamily, "caddie profile --with-family",
		"Family: no needs listed.")
}

// items lists dealbreakers or needs, one line each, or none.
func (p *page) items(label string, items []item, limit int, command, none string) {
	if len(items) == 0 {
		p.add("- %s", none)
		return
	}
	for _, i := range items[:min(limit, len(items))] {
		p.add("- %s, **%s**: %s%s", label, i.status, md(i.name, 90), weight(label, i.required))
	}
	p.extend(more(len(items), limit, command))
}

func weight(label string, required bool) string {
	switch {
	case label == "Dealbreaker":
		return ""
	case required:
		return " (required)"
	}
	return " (helpful)"
}
