package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/briefing"
)

func mustRun(t *testing.T, vars map[string]string, args ...string) {
	t.Helper()
	if r := runCaddie(t, vars, args...); r.code != exitOK {
		t.Fatalf("%v: %s", args, r.stderr)
	}
}

// The whole path: fit, salary, brief, then `outcome add` archives the page.
func TestBriefCommand(t *testing.T) {
	vars := salaryWorkspace(t)
	root := vars["CADDIE_WORKSPACE"]
	writeFile(t, filepath.Join(root, "preferences.yml"), prefs)

	r := runCaddie(t, vars, "brief", acmeSlug)
	fitRun, payRun := "`caddie fit "+acmeSlug+" --table -`", "`caddie salary "+acmeSlug+"`"
	if r.code != exitNotFound || !strings.Contains(r.stderr, fitRun) || !strings.Contains(r.stderr, payRun) {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}
	mustRun(t, vars, "fit", acmeSlug, "--table", fitTable)
	mustRun(t, vars, "salary", acmeSlug)
	r = runCaddie(t, vars, "brief", acmeSlug)
	var got briefing.Result
	if r.code != exitOK || json.Unmarshal([]byte(r.stdout), &got) != nil {
		t.Fatalf("exit %d: %s%s", r.code, r.stdout, r.stderr)
	}
	if got.Verdict != briefing.Apply || got.Rule != briefing.RuleNone ||
		got.Path != "briefings/"+acmeSlug+".md" {
		t.Errorf("%+v", got)
	}
	page := filepath.Join(root, got.Path)
	data, err := os.ReadFile(page)
	if err != nil || !strings.Contains(string(data), "**Verdict: APPLY.**") {
		t.Fatalf("%v:\n%s", err, data)
	}
	writeFile(t, page, strings.Replace(string(data), "(not written yet)", "Ask for 999999.", 1))
	if r = runCaddie(t, vars, "brief", acmeSlug); r.code != exitRefused || !strings.Contains(r.stderr, "999999") {
		t.Errorf("exit %d: %s", r.code, r.stderr)
	}
	mustRun(t, vars, "outcome", "add", acmeSlug, "applied")
	if _, err := os.Stat(filepath.Join(root, "applied", acmeSlug, "briefing.md")); err != nil {
		t.Errorf("briefing not archived: %v", err)
	}
}

// A portal org or name in the company field finds the portal's findings.
func TestBriefPortalEmployer(t *testing.T) {
	vars := salaryWorkspace(t)
	root := vars["CADDIE_WORKSPACE"]
	writeFile(t, filepath.Join(root, "preferences.yml"), prefs)
	writeFile(t, filepath.Join(root, "postings", "who-job.md"),
		"---\nslug: who-job\ntitle: Analyst\ncompany: WHO\nsource: portal:who\nstatus: saved\n---\n")
	mustRun(t, vars, "fit", "who-job", "--table", fitTable)
	mustRun(t, vars, "salary", "who-job")
	mustRun(t, vars, "brief", "who-job")
	data, err := os.ReadFile(filepath.Join(root, "briefings", "who-job.md"))
	if err != nil || !strings.Contains(string(data), "finding add world-health-organization --kind funding") ||
		!strings.Contains(string(data), "Start at <https://www.who.int/about/funding>") {
		t.Errorf("%v:\n%s", err, data)
	}
}

func TestBriefErrors(t *testing.T) {
	vars := salaryWorkspace(t)
	writeFile(t, filepath.Join(vars["CADDIE_WORKSPACE"], "preferences.yml"), prefs)
	cases := []struct {
		args []string
		code int
		want string
	}{
		{[]string{"brief"}, exitUsage, "brief <slug>"},
		{[]string{"brief", "a", "b"}, exitUsage, "brief <slug>"},
		{[]string{"brief", "../x"}, exitUsage, "not a posting slug"},
		{[]string{"brief", "no-such-job"}, exitNotFound, `no posting "no-such-job"`},
	}
	for _, c := range cases {
		r := runCaddie(t, vars, c.args...)
		if r.code != c.code || !strings.Contains(r.stderr, c.want) || r.stdout != "" {
			t.Errorf("%v: exit %d: %s", c.args, r.code, r.stderr)
		}
	}
}
