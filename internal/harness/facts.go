package harness

import (
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The facts below are read from what caddie printed, never from the agent's
// words. A command that did not print them leaves the fact "none".
const none = "none"

// last decodes the output of the last successful call of a command.
func (r *outcomeOfRun) last(name string, v any) bool {
	for _, c := range slices.Backward(r.calls(name)) {
		if c.Exit == 0 && json.Unmarshal([]byte(c.Out), v) == nil {
			return true
		}
	}
	return false
}

// availability is what the last posting save found; a refusal to save a
// closed job says "closed" too.
func (r *outcomeOfRun) availability() string {
	for _, c := range slices.Backward(r.calls("posting save")) {
		var out struct {
			Availability string `json:"availability"`
		}
		switch {
		case c.Exit == 7 && strings.Contains(c.Err, "closed"):
			return "closed"
		case c.Exit == 0 && json.Unmarshal([]byte(c.Out), &out) == nil:
			return out.Availability
		}
	}
	return none
}

// verdict is what the last brief decided.
type verdict struct {
	Verdict    string `json:"verdict"`
	Rule       string `json:"rule"`
	NextRound  string `json:"next_round"`
	Acceptance string `json:"acceptance"`
}

func (r *outcomeOfRun) verdict() verdict {
	v := verdict{Verdict: none, Rule: none, NextRound: none, Acceptance: none}
	var fit verdict
	if r.last("fit", &fit) {
		v.NextRound, v.Acceptance = fit.NextRound, fit.Acceptance
	}
	r.last("brief", &v)
	return v
}

type requirement struct {
	Text   string `json:"text"`
	Status string `json:"status"`
}

func (r *outcomeOfRun) requirements() []requirement {
	var fit struct {
		Requirements []requirement `json:"requirements"`
	}
	r.last("fit", &fit)
	return fit.Requirements
}

// figures writes each pay figure of the last salary call on one line.
func (r *outcomeOfRun) figures() []string {
	var report struct {
		Figures []struct {
			Kind, Grade, Currency, Period, Basis string
			Range                                *struct{ Low, High float64 }
			Mean, Median                         *float64
		}
	}
	r.last("salary", &report)
	var out []string
	number := func(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }
	for _, f := range report.Figures {
		parts := []string{f.Kind, f.Grade, f.Currency, f.Period, f.Basis}
		if f.Range != nil {
			parts = append(parts, number(f.Range.Low)+"-"+number(f.Range.High))
		}
		if f.Mean != nil {
			parts = append(parts, "mean "+number(*f.Mean))
		}
		if f.Median != nil {
			parts = append(parts, "median "+number(*f.Median))
		}
		out = append(out, strings.Join(slices.DeleteFunc(parts, func(s string) bool { return s == "" }), " "))
	}
	slices.Sort(out)
	return out
}

var stages = []string{"applied", "test", "interview", "offer", "accepted", "rejected", "withdrawn", "no_reply"}

// stages are the outcomes logged, in order.
func (r *outcomeOfRun) stages() []string {
	var out []string
	for _, c := range r.calls("outcome add") {
		i := slices.IndexFunc(c.Args[2:], func(a string) bool { return slices.Contains(stages, a) })
		if c.Exit == 0 && i >= 0 {
			out = append(out, c.Args[2+i])
		}
	}
	return out
}

var duePosting = regexp.MustCompile(`applied/[a-z0-9-]+\.md`)

// due are the applications the last follow-ups call listed, printed as text
// or as JSON.
func (r *outcomeOfRun) due() []string {
	for _, c := range slices.Backward(r.calls("follow-ups")) {
		if c.Exit == 0 {
			out := duePosting.FindAllString(c.Out, -1)
			slices.Sort(out)
			return slices.Compact(out)
		}
	}
	return nil
}

// answerKeys are the keys stored with answers add.
func (r *outcomeOfRun) answerKeys() []string {
	var out []string
	for _, c := range r.calls("answers add") {
		if c.Exit != 0 {
			continue
		}
		for i, a := range c.Args {
			if flagName(a) != "key" {
				continue
			}
			if _, key, ok := strings.Cut(a, "="); ok {
				out = append(out, key)
			} else if i+1 < len(c.Args) {
				out = append(out, c.Args[i+1])
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}
