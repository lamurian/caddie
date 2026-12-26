package briefing

import (
	"cmp"
	"fmt"
	"strings"
	"time"

	"github.com/lamurian/caddie/internal/availability"
	"github.com/lamurian/caddie/internal/fit"
)

// The verdicts.
const (
	Apply    = "apply"
	AskFirst = "ask_first"
	Skip     = "skip"
)

// The rules, in the order they are tried (PRD §6.2). RuleNone means no rule
// stands against applying.
const (
	RuleClosed             = "closed"
	RuleDealbreakerMissing = "dealbreaker_missing"
	RuleUnlikely           = "next_round_unlikely"
	RuleDealbreakerUnknown = "dealbreaker_unknown"
	RuleVisaUnknown        = "visa_unknown"
	RuleFamilyUnknown      = "family_unknown"
	RuleUnconfirmed        = "availability_unconfirmed"
	RuleNone               = "none"
)

// Decision is the verdict, the rule that decided it and every other rule that
// also applies.
type Decision struct {
	Verdict       string   `json:"verdict"`
	Rule          string   `json:"rule"`
	Reason        string   `json:"reason"`
	AlsoApplies   []string `json:"also_applies"`
	OpenQuestions []string `json:"open_questions"`
}

// opening says whether the job is open today: the posting's answer, except
// that a deadline gone by closes it.
func (in inputs) opening() (status, why string) {
	p := in.posting
	why = cmp.Or(p.AvailabilityEvidence, "no evidence was recorded")
	if p.Availability == availability.Closed {
		return availability.Closed, why
	}
	if d, err := time.Parse(time.DateOnly, p.Deadline); err == nil && d.Before(in.today) {
		return availability.Closed, fmt.Sprintf("the deadline %s has passed", p.Deadline)
	}
	if p.Availability == availability.Open {
		return availability.Open, why
	}
	return availability.Unconfirmed, why
}

// rule is one line of the verdict table: reason is "" when it does not apply.
type rule struct {
	id, verdict, reason string
	questions           []string
}

func (in inputs) rules() []rule {
	status, why := in.opening()
	deals := dealbreakers(in.fit)
	visa, family := in.needs(fit.KindVisa), in.needs(fit.KindFamily)
	missing := gating(deals, fit.StatusMissing)
	for _, items := range [][]item{visa, family, in.needs(fit.KindCareer)} {
		missing = append(missing, gating(items, fit.StatusMissing)...)
	}
	out := []rule{
		{id: RuleClosed, verdict: Skip},
		named(RuleDealbreakerMissing, Skip, "A dealbreaker is missing: %s.", "", missing),
		{id: RuleUnlikely, verdict: Skip},
		named(RuleDealbreakerUnknown, AskFirst, "A dealbreaker is not known: %s.",
			"dealbreaker not known: %s", gating(deals, fit.StatusUnknown)),
		named(RuleVisaUnknown, AskFirst, "Your visa need is not settled: %s.",
			"visa not known: %s", gating(visa, fit.StatusUnknown)),
		named(RuleFamilyUnknown, AskFirst, "A required family need is not known: %s.",
			"family need not known: %s", gating(family, fit.StatusUnknown)),
		{id: RuleUnconfirmed, verdict: AskFirst},
	}
	if status == availability.Closed {
		out[0].reason = "The job is closed: " + flat(why, 120) + "."
	}
	if in.fit.NextRound == fit.Unlikely {
		out[2].reason = fmt.Sprintf("The next-round band is unlikely (%d%% of the must requirements covered).",
			in.fit.Must.CoveragePercent)
	}
	if status == availability.Unconfirmed {
		out[6].reason = "It is not confirmed that the job is still open."
		out[6].questions = []string{"is the job still open?"}
	}
	return out
}

// named is a rule that applies when names is not empty.
func named(id, verdict, reason, question string, names []string) rule {
	r := rule{id: id, verdict: verdict}
	if len(names) == 0 {
		return r
	}
	list := names[0]
	if len(names) > 1 {
		list += fmt.Sprintf(" (and %d more)", len(names)-1)
	}
	r.reason = fmt.Sprintf(reason, strings.TrimRight(list, "."))
	for _, n := range names {
		if question != "" {
			r.questions = append(r.questions, fmt.Sprintf(question, n))
		}
	}
	return r
}

// decide takes the first rule that applies.
func decide(in inputs) Decision {
	d := Decision{Verdict: Apply, Rule: RuleNone, AlsoApplies: []string{}, OpenQuestions: []string{},
		Reason: fmt.Sprintf("Nothing blocks it: the job is open and the next-round band is %s.", in.fit.NextRound)}
	for _, r := range in.rules() {
		if r.reason == "" {
			continue
		}
		d.OpenQuestions = append(d.OpenQuestions, r.questions...)
		if d.Rule == RuleNone {
			d.Rule, d.Verdict, d.Reason = r.id, r.verdict, r.reason
			continue
		}
		d.AlsoApplies = append(d.AlsoApplies, r.id)
	}
	return d
}
