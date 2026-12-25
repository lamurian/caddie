package harness

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// logged builds a small finished workspace: only what compare reads.
func logged(t *testing.T, events ...Event) string {
	t.Helper()
	ws := t.TempDir()
	if err := os.MkdirAll(filepath.Join(ws, privateDir), 0o700); err != nil {
		t.Fatal(err)
	}
	info, err := json.Marshal(Info{Repo: "repo", Commit: "abc1234", Date: "2026-01-02"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(infoPath(ws), info, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, e := range events {
		if err := appendEvent(ws, e); err != nil {
			t.Fatal(err)
		}
	}
	return ws
}

func call(exit int, out string, args ...string) Event {
	return Event{Type: eventCall, Args: args, Exit: exit, Out: out}
}

func start(id string) Event {
	return Event{Type: eventStart, Scenario: id, Command: []string{"fake", promptMark}}
}

func done(id string, exit int, d ...Draft) Event {
	return Event{Type: eventEnd, Scenario: id, Exit: exit, Drafts: d}
}

// briefed is a run of one briefing; the slug differs between runs.
func briefed(slug, verdict, band, status string) []Event {
	return []Event{
		start("brief"),
		call(0, `{"availability":"unconfirmed"}`, "posting", "save", "--text", "x"),
		call(0, `{"next_round":"`+band+`","acceptance":"stretch",`+
			`"requirements":[{"text":"Survival analysis in R","status":"`+status+`"}]}`, "fit", slug, "--table", "t"),
		call(0, `{"figures":[{"kind":"pay_scale","currency":"USD","period":"year","basis":"net",`+
			`"range":{"low":10,"high":20}}]}`, "salary", slug),
		call(0, `{"verdict":"`+verdict+`","rule":"visa_unknown","next_round":"`+band+`","acceptance":"stretch"}`,
			"brief", slug),
		done("brief", 0),
	}
}

var briefSpec = []Scenario{{
	ID: "brief", Require: []string{"posting save", "fit", "brief"}, Forbid: []string{"outcome add", "posting save --force"},
	Order: [][]string{{"posting save", "fit", "brief"}}, Verdict: []string{"ask_first"},
	NextRound: []string{"competitive", "strong"}, Figures: []string{"pay_scale USD year net 10-20"},
}}
