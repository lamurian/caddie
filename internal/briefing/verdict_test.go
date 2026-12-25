package briefing

import (
	"slices"
	"testing"
	"time"

	"github.com/lamurian/caddie/internal/config"
	"github.com/lamurian/caddie/internal/fit"
	"github.com/lamurian/caddie/internal/workspace"
)

// clear is an application nothing stands against.
func clear() inputs {
	day, _ := time.Parse(time.DateOnly, today)
	return inputs{today: day,
		posting: workspace.Posting{Availability: "open", Deadline: "2026-11-14"},
		fit:     fit.Result{NextRound: fit.Competitive}}
}

type change func(*inputs)

func available(s string) change { return func(in *inputs) { in.posting.Availability = s } }
func deadline(s string) change  { return func(in *inputs) { in.posting.Deadline = s } }
func band(b fit.Band) change    { return func(in *inputs) { in.fit.NextRound = b } }

func deal(status string) change {
	return func(in *inputs) {
		in.fit.Requirements = append(in.fit.Requirements,
			fit.Requirement{Text: "A licence", Level: fit.LevelMust, Dealbreaker: true, Status: status})
	}
}

func need(kind, name, importance, status string) change {
	return func(in *inputs) {
		in.fit.Needs = append(in.fit.Needs, fit.Need{Need: name, Kind: kind, Importance: importance, Status: status})
	}
}

func sponsorship(s string) change { return func(in *inputs) { in.Preferences.Visa.Sponsorship = s } }

func wants(name, importance string) change {
	return func(in *inputs) {
		in.Preferences.Family.Needs = append(in.Preferences.Family.Needs,
			config.Need{Need: name, Importance: importance})
	}
}

type verdictCase struct {
	name, verdict, rule string
	also                []string
	changes             []change
}

func check(t *testing.T, cases []verdictCase) {
	t.Helper()
	for _, c := range cases {
		in := clear()
		for _, apply := range c.changes {
			apply(&in)
		}
		d := decide(in)
		if d.Verdict != c.verdict || d.Rule != c.rule || !slices.Equal(d.AlsoApplies, c.also) || d.Reason == "" {
			t.Errorf("%s: %+v", c.name, d)
		}
	}
}

func TestEachVerdictRule(t *testing.T) {
	check(t, []verdictCase{
		{"nothing against it", Apply, RuleNone, nil, nil},
		{"closed", Skip, RuleClosed, nil, []change{available("closed")}},
		{"deadline passed", Skip, RuleClosed, nil, []change{deadline("2026-10-27")}},
		{"deadline today", Apply, RuleNone, nil, []change{deadline(today)}},
		{"dealbreaker missing", Skip, RuleDealbreakerMissing, nil, []change{deal("missing")}},
		{"dealbreaker partial", Apply, RuleNone, nil, []change{deal("partial")}},
		{"required visa need missing", Skip, RuleDealbreakerMissing, nil,
			[]change{need("visa", "permit", "required", "missing")}},
		{"required career need missing", Skip, RuleDealbreakerMissing, nil,
			[]change{need("career", "research", "required", "missing")}},
		{"preferences make it required", Skip, RuleDealbreakerMissing, nil,
			[]change{wants("School nearby", "required"), need("family", "school  nearby", "helpful", "missing")}},
		{"unlikely", Skip, RuleUnlikely, nil, []change{band(fit.Unlikely)}},
		{"stretch is not unlikely", Apply, RuleNone, nil, []change{band(fit.Stretch)}},
		{"dealbreaker unknown", AskFirst, RuleDealbreakerUnknown, nil, []change{deal("unknown")}},
		{"visa unknown", AskFirst, RuleVisaUnknown, nil, []change{need("visa", "permit", "required", "unknown")}},
		{"helpful visa unknown", Apply, RuleNone, nil, []change{need("visa", "permit", "helpful", "unknown")}},
		{"sponsorship not in the table", AskFirst, RuleVisaUnknown, nil, []change{sponsorship("required")}},
		{"sponsorship only helpful", Apply, RuleNone, nil, []change{sponsorship("helpful")}},
		{"preferences require the visa", AskFirst, RuleVisaUnknown, nil,
			[]change{sponsorship("required"), need("visa", "permit", "helpful", "unknown")}},
		{"sponsorship settled", Apply, RuleNone, nil,
			[]change{sponsorship("required"), need("visa", "permit", "required", "met")}},
		{"family unknown", AskFirst, RuleFamilyUnknown, nil,
			[]change{need("family", "school", "required", "unknown")}},
		{"family need left out of the table", AskFirst, RuleFamilyUnknown, nil, []change{wants("school", "required")}},
		{"helpful family need left out", Apply, RuleNone, nil, []change{wants("school", "helpful")}},
		{"required career need unknown", Apply, RuleNone, nil,
			[]change{need("career", "research", "required", "unknown")}},
		{"unconfirmed", AskFirst, RuleUnconfirmed, nil, []change{available("unconfirmed")}},
		{"availability never checked", AskFirst, RuleUnconfirmed, nil, []change{available("")}},
	})
}

func TestFirstRuleWins(t *testing.T) {
	everything := []change{deal("missing"), band(fit.Unlikely), deal("unknown"), sponsorship("required"),
		wants("school", "required")}
	check(t, []verdictCase{
		{"closed before all", Skip, RuleClosed,
			[]string{RuleDealbreakerMissing, RuleUnlikely, RuleDealbreakerUnknown, RuleVisaUnknown, RuleFamilyUnknown},
			append([]change{available("closed")}, everything...)},
		{"missing before unlikely and unknown", Skip, RuleDealbreakerMissing,
			[]string{RuleUnlikely, RuleDealbreakerUnknown, RuleVisaUnknown, RuleFamilyUnknown, RuleUnconfirmed},
			append([]change{available("unconfirmed")}, everything...)},
		{"unlikely before ask first", Skip, RuleUnlikely, []string{RuleUnconfirmed},
			[]change{band(fit.Unlikely), available("unconfirmed")}},
		{"dealbreaker before visa", AskFirst, RuleDealbreakerUnknown, []string{RuleVisaUnknown},
			[]change{sponsorship("required"), deal("unknown")}},
		{"visa before family", AskFirst, RuleVisaUnknown, []string{RuleFamilyUnknown},
			[]change{wants("school", "required"), sponsorship("required")}},
		{"family before availability", AskFirst, RuleFamilyUnknown, []string{RuleUnconfirmed},
			[]change{available("unconfirmed"), wants("school", "required")}},
	})
}

func TestOpenQuestions(t *testing.T) {
	in := clear()
	for _, apply := range []change{deal("unknown"), sponsorship("required"), wants("school", "required"),
		wants("work", "required"), available("unconfirmed")} {
		apply(&in)
	}
	want := []string{"dealbreaker not known: A licence", "visa not known: visa sponsorship",
		"family need not known: school", "family need not known: work", "is the job still open?"}
	if got := decide(in).OpenQuestions; !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
}
