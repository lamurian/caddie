package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const searchPrefs = `roles:
  include: [data scientist, biostatistician]
  exclude: [sales engineer]
companies:
  exclude: [Vandelay]
sources:
  adzuna: {enabled: true, countries: [nl]}
  remotive: {enabled: true}
  arbeitnow: {enabled: false}
  greenhouse_boards: [acme]
  lever_boards: [globex]
`

var boards = fakeHTTP{
	"https://remotive.com/api/remote-jobs?search=data+scientist":                     "remotive.json",
	"https://remotive.com/api/remote-jobs?search=biostatistician":                    "remotive.json",
	"https://boards-api.greenhouse.io/v1/boards/acme/jobs?content=true":              "greenhouse-acme.json",
	"https://api.lever.co/v0/postings/globex?mode=json":                              "lever-globex.json",
	"https://boards-api.greenhouse.io/v1/boards/acme/jobs/123?pay_transparency=true": "greenhouse-acme-123.json",
}

// newWorkspace makes an empty workspace with preferences.yml and returns
// the env vars pointing at it.
func newWorkspace(t *testing.T, prefs string) map[string]string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "preferences.yml"), []byte(prefs), 0o600); err != nil {
		t.Fatal(err)
	}
	return map[string]string{"CADDIE_WORKSPACE": root}
}

func TestSeenListReportsHandEdits(t *testing.T) {
	vars := newWorkspace(t, "")
	state := filepath.Join(vars["CADDIE_WORKSPACE"], ".caddie")
	lines := `{"id":"a:1","status":"shown"}` + "\n\n" + `oops` + "\n" + `{"id":"a:2","status":"rejected"}` + "\n"
	if err := os.MkdirAll(state, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(state, "seen.jsonl"), []byte(lines), 0o600); err != nil {
		t.Fatal(err)
	}
	var out seenListOutput
	r := runCaddie(t, vars, "seen", "list")
	if err := json.Unmarshal([]byte(r.stdout), &out); err != nil || r.code != exitOK {
		t.Fatalf("exit %d, %v: %s", r.code, err, r.stdout)
	}
	if len(out.Entries) != 2 || len(out.Problems) != 2 || out.Problems[0].Line != 2 || out.Problems[1].Line != 3 {
		t.Errorf("got %+v", out)
	}
	r = runCaddie(t, vars, "seen", "list", "--rejected")
	if !strings.Contains(r.stdout, `"a:2"`) || strings.Contains(r.stdout, `"a:1"`) {
		t.Errorf("--rejected: %s", r.stdout)
	}
}
