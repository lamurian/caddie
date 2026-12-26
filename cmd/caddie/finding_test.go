package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	fhoURL   = "https://fho.example.org/budget"
	fhoQuote = "approved a programme budget that rises"
)

func findingWorkspace(t *testing.T) (string, map[string]string) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "portals", "fho.yml"), "name: Fictional Health Organization\n"+
		"listing_url: https://careers.fho.example.org/\nats: workday\njs_rendered: true\n"+
		"research:\n  - "+fhoURL+"\n")
	return root, map[string]string{"CADDIE_WORKSPACE": root}
}

func findingArgs(company, quote string) []string {
	return []string{"finding", "add", company, "--kind", "funding", "--source", fhoURL,
		"--date", "2026-10-01", "--quote", quote, "The budget grows by 5%."}
}

type findingShown struct {
	Company  string                      `json:"company"`
	Path     string                      `json:"path"`
	Findings map[string][]map[string]any `json:"findings"`
	Missing  []string                    `json:"missing_kinds"`
	Research []string                    `json:"research"`
}

func showFindings(t *testing.T, vars map[string]string, company string) findingShown {
	t.Helper()
	r := runCaddie(t, vars, "finding", "show", company)
	if r.code != exitOK {
		t.Fatalf("show: exit %d: %s", r.code, r.stderr)
	}
	var out findingShown
	if err := json.Unmarshal([]byte(r.stdout), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestFindingAddAndShow(t *testing.T) {
	root, vars := findingWorkspace(t)
	pages := fakeHTTP{fhoURL: "finding-budget.html"}
	empty := showFindings(t, vars, "fho")
	if len(empty.Missing) != 5 || len(empty.Research) != 1 || empty.Research[0] != fhoURL {
		t.Errorf("empty show: %+v", empty)
	}
	r := runWith(t, vars, pages, findingArgs("fho", fhoQuote)...)
	if r.code != exitOK || !strings.Contains(r.stdout, `"status": "checked"`) ||
		!strings.Contains(r.stdout, `"path": "findings/fictional-health-organization.md"`) {
		t.Fatalf("add: %+v", r)
	}
	got := showFindings(t, vars, "Fictional Health Organization")
	if got.Company != "Fictional Health Organization" || len(got.Findings["funding"]) != 1 || len(got.Missing) != 4 {
		t.Errorf("show: %+v", got)
	}
	if _, err := os.Stat(filepath.Join(root, "findings", "fictional-health-organization.md")); err != nil {
		t.Error(err)
	}
	other := showFindings(t, vars, "Acme")
	if other.Path != "findings/acme.md" || len(other.Research) != 0 {
		t.Errorf("unknown company: %+v", other)
	}
}

func TestFindingExitCodes(t *testing.T) {
	root, vars := findingWorkspace(t)
	pages := fakeHTTP{fhoURL: "finding-budget.html"}
	cases := []struct {
		args []string
		code int
		want string
	}{
		{[]string{"finding"}, exitUsage, "finding show <company>"},
		{[]string{"finding", "drop"}, exitUsage, `unknown subcommand "drop"`},
		{[]string{"finding", "show"}, exitUsage, "exactly one company"},
		{[]string{"finding", "add", "Acme"}, exitUsage, "one quoted fact"},
		{findingArgs("Acme", "too short a quote"), exitUsage, "at least 5 words"},
		{findingArgs("Acme", "a programme budget that falls by half"), exitRefused, "quote not on the page"},
	}
	for _, c := range cases {
		r := runWith(t, vars, pages, c.args...)
		if r.code != c.code || !strings.Contains(r.stderr, c.want) {
			t.Errorf("%v: exit %d %q, want %d %q", c.args, r.code, r.stderr, c.code, c.want)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "findings")); !os.IsNotExist(err) {
		t.Errorf("a refused finding wrote findings/: %v", err)
	}
	writeFile(t, filepath.Join(root, "findings", "acme.md"), "---\ncompany: Acme\n---\nnotes\n")
	r := runCaddie(t, vars, "finding", "show", "Acme")
	if r.code != exitMalformed || !strings.Contains(r.stderr, "acme.md:4: unexpected line") {
		t.Errorf("malformed: %+v", r)
	}
}

// A portal with no_fetch bars its domain for every company (ADR 0034).
func TestFindingAddRefusesNoFetchSite(t *testing.T) {
	root, vars := findingWorkspace(t)
	writeFile(t, filepath.Join(root, "portals", "fcc.yml"), "name: Fictional Consulting\n"+
		"listing_url: https://www.fcc.example.com/careers\nats: bespoke\n"+
		"skip_reason: the terms forbid automated collection\nno_fetch: true\n")
	const source = "https://insights.fcc.example.com/about"
	for _, company := range []string{"Fictional Consulting", "Acme"} {
		args := findingArgs(company, fhoQuote)
		args[6] = source
		r := runWith(t, vars, fakeHTTP{source: "finding-budget.html"}, args...)
		if r.code != exitRefused || !strings.Contains(r.stderr, "read the page yourself") {
			t.Errorf("%s: exit %d %q", company, r.code, r.stderr)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "findings")); !os.IsNotExist(err) {
		t.Errorf("a refused finding wrote findings/: %v", err)
	}
}
