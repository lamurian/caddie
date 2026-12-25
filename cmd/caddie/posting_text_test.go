package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const jobText = "Title: Data Analyst\nCompany: Initech\nWe analyse data.\n"

// tempFile writes content to a new file outside the workspace.
func tempFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "job.txt")
	writeFile(t, path, content)
	return path
}

// `posting save --text` reads a file or stdin, and `add-page` adds to it.
func TestPostingTextCommands(t *testing.T) {
	vars := newWorkspace(t, "")
	file := tempFile(t, jobText)
	r := runCaddie(t, vars, "posting", "save", "--text", file)
	if r.code != exitOK || !strings.Contains(r.stdout, `"slug": "data-analyst-at-initech"`) ||
		!strings.Contains(r.stdout, `"availability": "unconfirmed"`) {
		t.Fatalf("save: %+v", r)
	}
	var out, errOut bytes.Buffer
	code := run([]string{"posting", "save", "--text", "-", "--title", "Statistician"}, env{
		stdin: strings.NewReader("Company: Initech\nWe count.\n"), stdout: &out, stderr: &errOut,
		lookup:   func(k string) (string, bool) { v, ok := vars[k]; return v, ok },
		dotenv:   filepath.Join(t.TempDir(), "absent.env"),
		lookPath: func(string) (string, error) { return "", os.ErrNotExist },
		today:    func() string { return "2026-10-28" },
	})
	if code != exitOK || !strings.Contains(out.String(), "statistician-at-initech") {
		t.Errorf("stdin: %d %s%s", code, out.String(), errOut.String())
	}
	r = runCaddie(t, vars, "posting", "add-page", "data-analyst-at-initech", "--text", file,
		"--url", "https://jobs.example.org/tor")
	if r.code != exitOK || !strings.Contains(r.stdout, `"path": "postings/data-analyst-at-initech.md"`) ||
		!strings.Contains(r.stdout, `"status": "pasted"`) {
		t.Errorf("add-page: %+v", r)
	}
}

func TestPostingTextExitCodes(t *testing.T) {
	vars := newWorkspace(t, "")
	root := vars["CADDIE_WORKSPACE"]
	portal, err := os.ReadFile("../../portals/mckinsey.yml")
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "portals", "mckinsey.yml"), string(portal))
	bare := tempFile(t, "We hire.\n")
	const firm = "https://www.mckinsey.com/careers/search-jobs/jobs/associate-1"
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"save", firm}, exitRefused, "open the page and paste its text"},
		{[]string{"save", "http://169.254.169.254/latest/"}, exitRefused, "address refused"},
		{[]string{"save", "--text", bare}, exitUsage, "--title and --company"},
		{[]string{"save", "--text", bare, "--title", "Analyst"}, exitUsage, "add --company"},
		{[]string{"save", "--text", "absent.txt"}, exitNotFound, "no file absent.txt"},
		{[]string{"save", "--text", bare, "https://example.org/"}, exitUsage, "not both"},
		{[]string{"save", "--text", bare, "--url", "tor.pdf"}, exitUsage, "not an http(s) URL"},
		{[]string{"save", "--title", "Analyst", "https://example.org/"}, exitUsage, "go with --text"},
		{[]string{"save", "--text", "-"}, exitUsage, "no standard input"},
		{[]string{"add-page", "x"}, exitUsage, "posting add-page <slug>"},
		{[]string{"add-page", "x", "https://example.org/", "--text", bare}, exitUsage, "posting add-page <slug>"},
		{[]string{"add-page", "x", "ftp://example.org/"}, exitUsage, "not an http(s) URL"},
		{[]string{"add-page", "x", "https://example.org/a b"}, exitUsage, "holds spaces"},
		{[]string{"add-page", "../x", "https://example.org/"}, exitUsage, ""},
		{[]string{"add-page", "x", "https://example.org/"}, exitNotFound, "no x.md in postings/"},
	} {
		r := runCaddie(t, vars, append([]string{"posting"}, c.args...)...)
		if r.code != c.code || !strings.Contains(r.stderr, c.want) {
			t.Errorf("%v: %+v, want %d and %q", c.args, r, c.code, c.want)
		}
	}
	if found, _ := filepath.Glob(filepath.Join(root, "postings", "*.md")); len(found) != 0 {
		t.Errorf("wrote %v", found)
	}
}

// A saved no-fetch posting is never requested by check or add-page.
func TestPostingNoFetchSaved(t *testing.T) {
	vars := newWorkspace(t, "")
	portal, err := os.ReadFile("../../portals/mckinsey.yml")
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(vars["CADDIE_WORKSPACE"], "portals", "mckinsey.yml"), string(portal))
	file := tempFile(t, "Title: Associate\nWe advise.\n")
	const firm = "https://www.mckinsey.com/careers/search-jobs/jobs/associate-1"
	r := runCaddie(t, vars, "posting", "save", "--text", file, "--url", firm)
	if r.code != exitOK || !strings.Contains(r.stdout, `"slug": "associate-at-mckinsey-company"`) {
		t.Fatalf("save: %+v", r)
	}
	for _, args := range [][]string{
		{"check", "associate-at-mckinsey-company"}, {"add-page", "associate-at-mckinsey-company", firm},
	} {
		if r = runCaddie(t, vars, append([]string{"posting"}, args...)...); r.code != exitRefused {
			t.Errorf("%v: %+v", args, r)
		}
	}
}
