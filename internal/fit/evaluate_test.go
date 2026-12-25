package fit

import (
	"reflect"
	"strings"
	"testing"
)

// musts builds a table of must requirements with the given statuses; the
// claims quote a line of the fixture history.
func musts(met, partial, missing, unknown int) Table {
	var t Table
	for status, n := range map[string]int{StatusMet: met, StatusPartial: partial,
		StatusMissing: missing, StatusUnknown: unknown} {
		for range n {
			t.Requirements = append(t.Requirements, &Requirement{Text: status, Level: LevelMust,
				Status: status, Evidence: "Automated weekly dashboards with Python"})
		}
	}
	return t
}

func corpus(t *testing.T, answers ...string) *Corpus {
	t.Helper()
	c, err := NewCorpus("../../testdata/history", answers)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestBandBoundaries(t *testing.T) {
	cases := []struct {
		met, partial, missing, unknown, percent int
		next, acceptance                        Band
	}{
		{20, 0, 0, 0, 100, Strong, Competitive},
		{17, 0, 3, 0, 85, Strong, Competitive},
		{16, 1, 3, 0, 82, Competitive, Stretch},
		{16, 2, 2, 0, 85, Strong, Competitive},
		{13, 0, 7, 0, 65, Competitive, Stretch},
		{12, 1, 7, 0, 62, Stretch, Unlikely},
		{8, 0, 12, 0, 40, Stretch, Unlikely},
		{7, 1, 12, 0, 37, Unlikely, Unlikely},
		{0, 0, 1, 1, 0, Unlikely, Unlikely},
		{199, 0, 36, 0, 84, Competitive, Stretch}, // 84.7% is not 85%
		{1, 0, 0, 1, 50, Stretch, Unlikely},       // unknown scores 0
	}
	c := corpus(t)
	for _, tc := range cases {
		r := Evaluate("s", "2026-12-25", musts(tc.met, tc.partial, tc.missing, tc.unknown), c)
		if r.NextRound != tc.next || r.Acceptance != tc.acceptance ||
			r.Must.CoveragePercent != tc.percent || r.AcceptanceConfidence != "low" {
			t.Errorf("%+v: got %s/%s %d%%", tc, r.NextRound, r.Acceptance, r.Must.CoveragePercent)
		}
	}
}

// Ten of ten musts are met; one gate decides whether the band is capped.
func TestDealbreakerAndNeedCaps(t *testing.T) {
	need := func(importance, status string) Table {
		tb := musts(10, 0, 0, 0)
		tb.Needs = []*Need{{Need: "gate", Kind: KindVisa, Importance: importance, Status: status}}
		return tb
	}
	breaker := func(level, status string) Table {
		tb := musts(10, 0, 0, 0)
		tb.Requirements = append(tb.Requirements, &Requirement{Text: "gate", Level: level,
			Dealbreaker: true, Status: status, Evidence: "invented licence to practise"})
		return tb
	}
	gate, none := []string{"gate"}, []string{}
	cases := []struct {
		name               string
		table              Table
		next               Band
		blockers, unknowns []string
	}{
		{"required need missing", need("required", "missing"), Unlikely, gate, none},
		{"required need unknown", need("required", "unknown"), Strong, none, gate},
		{"required need met", need("required", "met"), Strong, none, none},
		{"helpful need missing", need("helpful", "missing"), Strong, none, none},
		{"helpful need unknown", need("helpful", "unknown"), Strong, none, none},
		{"dealbreaker missing", breaker("must", "missing"), Unlikely, gate, none},
		{"dealbreaker unproven", breaker("must", "met"), Unlikely, gate, none},
		{"desirable dealbreaker", breaker("desirable", "partial"), Unlikely, gate, none},
		{"dealbreaker unknown", breaker("desirable", "unknown"), Strong, none, gate},
	}
	c := corpus(t)
	for _, tc := range cases {
		r := Evaluate("s", "2026-12-25", tc.table, c)
		if r.NextRound != tc.next || !reflect.DeepEqual(r.Blockers, tc.blockers) ||
			!reflect.DeepEqual(r.Unknowns, tc.unknowns) {
			t.Errorf("%s: %s blockers %v unknowns %v", tc.name, r.NextRound, r.Blockers, r.Unknowns)
		}
	}
}

func TestDesirableNeverChangesTheBand(t *testing.T) {
	tb := musts(1, 0, 0, 0)
	for _, s := range []string{StatusMissing, StatusMissing, StatusUnknown, StatusPartial} {
		tb.Requirements = append(tb.Requirements, &Requirement{Text: s, Level: LevelDesirable,
			Status: s, Evidence: "Ran weekly R labs"})
	}
	r := Evaluate("s", "2026-12-25", tb, corpus(t))
	want := Counts{Total: 4, Partial: 1, Missing: 2, Unknown: 1, CoveragePercent: 12}
	if r.NextRound != Strong || r.Desirable != want {
		t.Errorf("%s %+v", r.NextRound, r.Desirable)
	}
}

func TestDowngradeIsReportedAndInputKept(t *testing.T) {
	tb := musts(0, 1, 0, 0)
	tb.Requirements[0].Evidence = "Deployed neural networks at scale"
	r := Evaluate("s", "2026-12-25", tb, corpus(t))
	got := r.Requirements[0]
	if got.Status != StatusMissing || !got.Downgraded || got.Origin != "" ||
		!strings.Contains(got.Reason, "not found") || r.Must.Missing != 1 || r.Must.Partial != 0 {
		t.Errorf("%+v %+v", got, r.Must)
	}
	if tb.Requirements[0].Status != StatusPartial {
		t.Error("the input table was changed")
	}
}
