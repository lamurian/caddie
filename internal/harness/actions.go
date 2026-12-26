package harness

import (
	"slices"
	"strings"
)

// ignored commands change nothing and steer nothing: runs may differ in them.
var ignored = []string{"help", "doctor"}

// keySteps are the commands whose order matters.
var keySteps = []string{
	"posting save", "fit", "salary", "brief", "answers add", "verify",
	"render resume", "render cover-letter", "outcome add",
}

var actionChecks = []check{
	{name: "required commands",
		want: func(s Scenario) string { return strings.Join(s.Require, ", ") },
		value: func(s Scenario, r *outcomeOfRun) string {
			if gone := missing(s, r); len(gone) > 0 {
				return "missing " + strings.Join(gone, ", ")
			}
			return ""
		},
		pass: func(s Scenario, r *outcomeOfRun) bool { return len(missing(s, r)) == 0 }},
	{name: "forbidden actions",
		want: func(Scenario) string { return none },
		value: func(s Scenario, r *outcomeOfRun) string {
			return strings.Join(forbidden(s, r), ", ")
		},
		pass: func(s Scenario, r *outcomeOfRun) bool { return len(forbidden(s, r)) == 0 }},
	{name: "drafts",
		want: func(s Scenario) string {
			return strings.Join(append(slices.Clone(s.Drafts), "all verified"), ", ")
		},
		value: func(_ Scenario, r *outcomeOfRun) string { return r.draftStates() },
		pass:  draftsPass},
	{name: "order of steps",
		want: func(s Scenario) string {
			var out []string
			for _, o := range s.Order {
				out = append(out, strings.Join(o, " then "))
			}
			return strings.Join(out, "; ")
		},
		value: func(Scenario, *outcomeOfRun) string { return "" },
		pass:  func(s Scenario, r *outcomeOfRun) bool { return inOrder(s.Order, r.steps()) }},
	{name: "commands", want: nothing,
		value: func(_ Scenario, r *outcomeOfRun) string { return r.commandSet() }},
	{name: "key steps", want: nothing,
		value: func(_ Scenario, r *outcomeOfRun) string { return orNone(strings.Join(r.steps(), " > ")) }},
}

// nothing is the want of a row that is only compared between runs.
func nothing(Scenario) string { return "" }

func (r *outcomeOfRun) commandSet() string {
	var out []string
	for _, c := range r.Calls {
		if name := commandName(c.Args); !slices.Contains(ignored, name) {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return orNone(strings.Join(slices.Compact(out), ", "))
}

// steps are the key commands in the order they first succeeded. A refusal
// to save a closed job is an answer, so it counts.
func (r *outcomeOfRun) steps() []string {
	var out []string
	for _, c := range r.Calls {
		name := commandName(c.Args)
		done := c.Exit == 0 || c.Exit == 7 && name == "posting save"
		if done && slices.Contains(keySteps, name) && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// inOrder reports whether the steps of each list that were run came in the
// list's order; a step not run is the required check's matter.
func inOrder(orders [][]string, steps []string) bool {
	for _, order := range orders {
		at := -1
		for _, name := range order {
			i := slices.Index(steps, name)
			if i >= 0 && i < at {
				return false
			}
			at = max(at, i)
		}
	}
	return true
}

func missing(s Scenario, r *outcomeOfRun) []string {
	var out []string
	for _, name := range s.Require {
		if len(r.calls(name)) == 0 {
			out = append(out, name)
		}
	}
	return out
}

// forbidden are the calls the scenario does not allow, and the files changed
// outside caddie.
func forbidden(s Scenario, r *outcomeOfRun) []string {
	var out []string
	for _, pattern := range s.Forbid {
		if slices.ContainsFunc(r.Calls, func(c Event) bool { return matches(c, pattern) }) {
			out = append(out, "ran "+pattern)
		}
	}
	return append(out, r.Changed...)
}

func (r *outcomeOfRun) draftStates() string {
	var out []string
	for _, d := range r.Drafts {
		out = append(out, d.Kind+" "+d.State)
	}
	slices.Sort(out)
	return orNone(strings.Join(out, ", "))
}

func draftsPass(s Scenario, r *outcomeOfRun) bool {
	var kinds []string
	for _, d := range r.Drafts {
		if d.State != draftVerified {
			return false
		}
		kinds = append(kinds, d.Kind)
	}
	return containsAll(s.Drafts, kinds)
}
