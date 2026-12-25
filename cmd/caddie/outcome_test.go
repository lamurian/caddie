package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/outcome"
)

// appliedWorkspace is renderWorkspace plus both PDFs, a briefing, an email
// and a fit result.
func appliedWorkspace(t *testing.T) (map[string]string, string) {
	t.Helper()
	vars, root := renderWorkspace(t, "rendered")
	writeFile(t, filepath.Join(root, "resumes", resumePDF), "%PDF-r")
	writeFile(t, filepath.Join(root, "cover-letters", letterPDF), "%PDF-l")
	writeFile(t, filepath.Join(root, "briefings", acmeSlug+".md"), "brief")
	writeFile(t, filepath.Join(root, "emails", acmeSlug+"-enquiry.md"), "mail")
	writeFile(t, filepath.Join(root, ".caddie", "fit", acmeSlug+".json"),
		`{"next_round":"strong","acceptance":"competitive"}`)
	return vars, root
}

func TestOutcomeAddApplied(t *testing.T) {
	vars, root := appliedWorkspace(t)
	r := runCaddie(t, vars, "outcome", "add", acmeSlug, "applied", "--note", "online")
	if r.code != exitOK || r.stderr != "" {
		t.Fatalf("exit %d: %s%s", r.code, r.stdout, r.stderr)
	}
	var out outcome.Result
	if err := json.Unmarshal([]byte(r.stdout), &out); err != nil {
		t.Fatal(err)
	}
	dir := "applied/" + acmeSlug + "/"
	want := []string{dir + "resume.md", dir + "cover-letter.md", dir + resumePDF, dir + letterPDF,
		dir + "briefing.md", dir + "emails/" + acmeSlug + "-enquiry.md"}
	if out.At != "2026-10-28" || out.NextRound != "strong" || out.Acceptance != "competitive" ||
		out.FollowUpAfter != "2026-11-11" || !slices.Equal(out.Moved, want) {
		t.Errorf("result %+v", out)
	}
	for _, p := range append(want, out.Posting) {
		if _, err := os.Stat(filepath.Join(root, p)); err != nil {
			t.Errorf("not moved: %v", err)
		}
	}
	if _, err := os.Stat(postingFile(root)); !os.IsNotExist(err) {
		t.Errorf("posting still in postings/: %v", err)
	}
}

// An archived email still verifies where it is: its directory is emails/.
func TestOutcomeArchivedEmailVerifies(t *testing.T) {
	vars, root := appliedWorkspace(t)
	writeFile(t, filepath.Join(root, "emails", acmeSlug+"-enquiry.md"),
		"Subject: Senior Data Scientist at Acme\n\nDear Hiring Committee,\n\nKind regards,\n")
	if r := runCaddie(t, vars, "outcome", "add", acmeSlug, "applied"); r.code != exitOK {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}
	path := filepath.Join(root, "applied", acmeSlug, "emails", acmeSlug+"-enquiry.md")
	if r := runCaddie(t, vars, "verify", path); r.code != exitOK || strings.Contains(r.stdout, "no posting") {
		t.Errorf("verify: exit %d: %s%s", r.code, r.stdout, r.stderr)
	}
}

func TestOutcomeStagesListStats(t *testing.T) {
	vars, root := appliedWorkspace(t)
	for _, args := range [][]string{{"applied"}, {"interview", "--on", "2026-10-27"}, {"rejected"}} {
		r := runCaddie(t, vars, append([]string{"outcome", "add", acmeSlug}, args...)...)
		if r.code != exitOK {
			t.Fatalf("%v: exit %d: %s", args, r.code, r.stderr)
		}
	}
	r := runCaddie(t, vars, "outcome", "list", acmeSlug)
	if r.code != exitOK || strings.Count(r.stdout, `"slug"`) != 3 || !strings.Contains(r.stdout, `"at": "2026-10-27"`) {
		t.Errorf("list: exit %d: %s%s", r.code, r.stdout, r.stderr)
	}
	r = runCaddie(t, vars, "outcome", "stats")
	if r.code != exitOK || !strings.Contains(r.stdout, `"applications": 1`) ||
		!strings.Contains(r.stdout, `"rate": ""`) || !strings.Contains(r.stdout, "19 more to go") {
		t.Errorf("stats: exit %d: %s%s", r.code, r.stdout, r.stderr)
	}
	writeFile(t, filepath.Join(root, ".caddie", "outcomes.jsonl"), "oops\n")
	r = runCaddie(t, vars, "outcome", "list")
	if r.code != exitOK || !strings.Contains(r.stdout, `"outcomes": []`) || !strings.Contains(r.stdout, `"line": 1`) {
		t.Errorf("problems: exit %d: %s%s", r.code, r.stdout, r.stderr)
	}
}

func TestOutcomeErrors(t *testing.T) {
	vars, root := appliedWorkspace(t)
	cases := []struct {
		args []string
		code int
		want string
	}{
		{nil, exitUsage, "want `outcome add"},
		{[]string{"bogus"}, exitUsage, "want `outcome add"},
		{[]string{"add", acmeSlug}, exitUsage, "want `outcome add"},
		{[]string{"add", "../x", "applied"}, exitUsage, "slug"},
		{[]string{"add", acmeSlug, "hired"}, exitUsage, "unknown stage"},
		{[]string{"add", acmeSlug, "applied", "--on", "2026-10-29"}, exitUsage, "future"},
		{[]string{"add", acmeSlug, "applied", "--on", "28.10.2026"}, exitUsage, "YYYY-MM-DD"},
		{[]string{"add", acmeSlug, "interview"}, exitIllegalState, "applied` before"},
		{[]string{"add", "nope", "applied"}, exitNotFound, "no such posting"},
		{[]string{"list", "nope"}, exitNotFound, "no posting"},
		{[]string{"list", "a", "b"}, exitUsage, "want `outcome add"},
		{[]string{"stats", "extra"}, exitUsage, "unexpected argument"},
	}
	for _, c := range cases {
		r := runCaddie(t, vars, append([]string{"outcome"}, c.args...)...)
		if r.code != c.code || !strings.Contains(r.stderr, c.want) || r.stdout != "" {
			t.Errorf("%v: exit %d, want %d: %q %q", c.args, r.code, c.code, r.stdout, r.stderr)
		}
	}
	if _, err := os.Stat(postingFile(root)); err != nil {
		t.Errorf("posting moved: %v", err)
	}
}

// The commands of v2 are gone.
func TestRemovedCommands(t *testing.T) {
	vars, _ := appliedWorkspace(t)
	if r := runCaddie(t, vars, "move", acmeSlug, "applied"); r.code != exitUsage ||
		!strings.Contains(r.stderr, `unknown command "move"`) {
		t.Errorf("move: exit %d: %s", r.code, r.stderr)
	}
	if r := runCaddie(t, vars, "posting", "steps", acmeSlug, "x"); r.code != exitUsage ||
		!strings.Contains(r.stderr, "posting save <url>") {
		t.Errorf("posting steps: exit %d: %s", r.code, r.stderr)
	}
}

// follow-ups leaves out an application that has ended.
func TestFollowUpsSkipsLoggedEnd(t *testing.T) {
	vars := fuAll(t)
	if r := runCaddie(t, vars, "outcome", "add", "due", "no_reply"); r.code != exitOK {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}
	r := runCaddie(t, vars, "follow-ups", "--json")
	if r.code != exitOK || !strings.Contains(r.stdout, `"follow_ups": [],`) ||
		!strings.Contains(r.stdout, "manual/steps.md") {
		t.Errorf("exit %d: %s%s", r.code, r.stdout, r.stderr)
	}
}
