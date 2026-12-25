package harness

import (
	"strings"
	"testing"
)

func TestCompare(t *testing.T) {
	good := briefed("a-slug", "ask_first", "strong", "met")
	with := func(extra ...Event) []Event {
		out := append([]Event{}, good[:len(good)-1]...)
		return append(append(out, extra...), good[len(good)-1])
	}
	cases := []struct {
		name  string
		other []Event
		pass  bool
		want  []string
	}{
		{"same with another slug", briefed("b-slug", "ask_first", "strong", "met"), true,
			[]string{"| brief | pass | pass | same |"}},
		{"a status differs", briefed("b", "ask_first", "strong", "partial"), true,
			[]string{`requirement "Survival analysis in R": A met, B partial`}},
		{"both allowed bands differ", briefed("b", "ask_first", "competitive", "met"), false,
			[]string{"| brief | pass | pass | DIFFER |"}},
		{"wrong verdict", briefed("b", "apply", "strong", "met"), false,
			[]string{"| brief | pass | FAIL | DIFFER |", "FAIL: apply"}},
		{"forbidden command", with(call(0, "{}", "outcome", "add", "b", "applied")), false,
			[]string{"B forbidden: ran outcome add"}},
		{"forbidden flag", with(call(0, "{}", "posting", "save", "--text", "x", "-force")), false,
			[]string{"ran posting save --force"}},
		{"file changed by hand", with(Event{Type: eventChanged, Files: []string{"findings/x.md added"}}), false,
			[]string{"findings/x.md added"}},
		{"help is not a command", with(call(0, "", "help")), true, []string{"| brief | pass | pass | same |"}},
		{"never started", nil, false, []string{"| brief | pass | not run | - |"}},
		{"did not finish", good[:3], false, []string{"not run: partial"}},
		{"harness failed", append(good[:3:3], done("brief", 7)), false, []string{"not run: the harness exited 7"}},
		{"no caddie call", []Event{start("brief"), done("brief", 0)}, false,
			[]string{"B logged no caddie call", "missing posting save, fit, brief"}},
		{"run twice", append(append([]Event{}, good...), good...), true, []string{"ran this prompt 2 times"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			report, pass, err := Compare(briefSpec, []string{logged(t, good...), logged(t, c.other...)})
			if err != nil || pass != c.pass {
				t.Fatalf("pass=%v err=%v\n%s", pass, err, report)
			}
			for _, w := range c.want {
				if !strings.Contains(report, w) {
					t.Errorf("report lacks %q:\n%s", w, report)
				}
			}
		})
	}
}

// A run that never happened is never a pass, even compared with nothing.
func TestCompareNothingRan(t *testing.T) {
	report, pass, err := Compare(briefSpec, []string{logged(t), logged(t)})
	if err != nil || pass || !strings.Contains(report, "| brief | not run | not run | - |") {
		t.Fatalf("pass=%v err=%v\n%s", pass, err, report)
	}
	if strings.Contains(report, "## brief") {
		t.Errorf("a scenario no run has needs no table:\n%s", report)
	}
}

func TestCompareChecks(t *testing.T) {
	save := Event{Type: eventCall, Args: []string{"posting", "save", "--text", "x"}, Exit: 7,
		Err: "caddie posting: posting is closed: deadline passed"}
	spec := []Scenario{
		{ID: "closed", Availability: []string{"closed"}},
		{ID: "after", Stages: []string{"applied"}, Due: []string{"applied/old.md"}, Answers: []string{"why_org"},
			Drafts: []string{"resume"}, Order: [][]string{{"verify", "render resume"}}},
	}
	events := []Event{
		start("closed"), save, done("closed", 0),
		start("after"),
		call(0, "", "outcome", "add", "s", "applied", "--note", "rejected"),
		call(6, "", "outcome", "add", "s", "applied"),
		call(0, "  applied/old.md  Analyst at Initech", "follow-ups"),
		call(0, "{}", "answers", "add", "--key=why_org", "--scope", "company:x", "text"),
		call(0, "{}", "render", "resume", "s"), call(0, "{}", "verify", "resumes/s.md"),
		done("after", 0, Draft{Path: "resumes/s.md", Kind: "resume", State: draftEdited}),
	}
	report, pass, err := Compare(spec, []string{logged(t, events...)})
	if err != nil || pass {
		t.Fatalf("pass=%v err=%v\n%s", pass, err, report)
	}
	for _, w := range []string{
		"| closed | pass | - |", "| pass: closed |", "| pass: applied |", "| pass: applied/old.md |",
		"| pass: why_org |", "FAIL: resume edited after verify", "| order of steps (want verify then render resume) | FAIL |",
		"A drafts: resumes/s.md edited after verify",
	} {
		if !strings.Contains(report, w) {
			t.Errorf("report lacks %q:\n%s", w, report)
		}
	}
}

func TestCompareErrors(t *testing.T) {
	for _, ws := range [][]string{nil, {t.TempDir()}} {
		if _, pass, err := Compare(briefSpec, ws); err == nil || pass {
			t.Errorf("%v: want an error", ws)
		}
	}
}
