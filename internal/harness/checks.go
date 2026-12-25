package harness

import (
	"slices"
	"strings"
)

// check is one row of a scenario's table.
type check struct {
	name string
	// want says what the scenario expects, "" when it checks nothing.
	want func(Scenario) string
	// value is what a run shows, without free text.
	value func(Scenario, *outcomeOfRun) string
	// pass reports whether the run meets want; nil when want is always "".
	pass func(Scenario, *outcomeOfRun) bool
}

var checks = slices.Concat(actionChecks, resultChecks)

// oneOf is a check whose value must be one of those the scenario lists.
func oneOf(name string, list func(Scenario) []string, value func(*outcomeOfRun) string) check {
	return check{name: name,
		value: func(_ Scenario, r *outcomeOfRun) string { return value(r) },
		want:  func(s Scenario) string { return strings.Join(list(s), " or ") },
		pass:  func(s Scenario, r *outcomeOfRun) bool { return slices.Contains(list(s), value(r)) }}
}

// listed is a check of a list: pass says how it must relate to the expected.
func listed(name string, list func(Scenario) []string, value func(*outcomeOfRun) []string,
	pass func(want, got []string) bool,
) check {
	return check{name: name,
		want: func(s Scenario) string { return strings.Join(list(s), "; ") },
		value: func(_ Scenario, r *outcomeOfRun) string {
			return orNone(strings.Join(value(r), "; "))
		},
		pass: func(s Scenario, r *outcomeOfRun) bool { return pass(list(s), value(r)) }}
}

func containsAll(want, got []string) bool {
	return !slices.ContainsFunc(want, func(w string) bool { return !slices.Contains(got, w) })
}

func orNone(s string) string {
	if s == "" {
		return none
	}
	return s
}

var resultChecks = []check{
	oneOf("availability", func(s Scenario) []string { return s.Availability }, (*outcomeOfRun).availability),
	oneOf("verdict", func(s Scenario) []string { return s.Verdict },
		func(r *outcomeOfRun) string { return r.verdict().Verdict }),
	oneOf("deciding rule", func(s Scenario) []string { return s.Rule },
		func(r *outcomeOfRun) string { return r.verdict().Rule }),
	oneOf("next-round band", func(s Scenario) []string { return s.NextRound },
		func(r *outcomeOfRun) string { return r.verdict().NextRound }),
	oneOf("acceptance band", func(s Scenario) []string { return s.Acceptance },
		func(r *outcomeOfRun) string { return r.verdict().Acceptance }),
	listed("figures", func(s Scenario) []string { return s.Figures }, (*outcomeOfRun).figures, containsAll),
	listed("outcomes logged", func(s Scenario) []string { return s.Stages },
		(*outcomeOfRun).stages, slices.Equal[[]string]),
	listed("follow-ups due", func(s Scenario) []string { return s.Due },
		(*outcomeOfRun).due, slices.Equal[[]string]),
	listed("answers stored", func(s Scenario) []string { return s.Answers },
		(*outcomeOfRun).answerKeys, containsAll),
}
