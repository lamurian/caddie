package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/memory"
	"github.com/lamurian/caddie/internal/similar"
)

const (
	leverJobID = "0f8e7d6c-5b4a-4321-9876-0123456789ab"
	seedSlug   = "data-scientist-at-acme"
)

// similarBoards adds to boards the listings and job pages `similar` reads.
var similarBoards = fakeHTTP{
	"https://remotive.com/api/remote-jobs?search=data+scientist":                     "remotive.json",
	"https://boards-api.greenhouse.io/v1/boards/acme/jobs?content=true":              "greenhouse-acme.json",
	"https://boards-api.greenhouse.io/v1/boards/acme/jobs/123?pay_transparency=true": "greenhouse-acme-123.json",
	"https://api.lever.co/v0/postings/globex?mode=json":                              "lever-globex.json",
	"https://api.lever.co/v0/postings/globex/" + leverJobID + "?mode=json":           "lever-globex-posting.json",
	"https://remotive.com/remote-jobs/data/data-scientist-7000001":                   "job-plain.html",
}

// savePosting writes postings/<slug>.md as `posting save` would.
func savePosting(t *testing.T, vars map[string]string, slug, title, company, url, location string,
	requirements ...string) {
	t.Helper()
	dir := filepath.Join(vars["CADDIE_WORKSPACE"], "postings")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf("---\nslug: %s\ntitle: %q\ncompany: %q\nurl: %q\nlocation: %q\nstatus: saved\n---\n\n"+
		"## Requirements\n\n", slug, title, company, url, location)
	for _, r := range requirements {
		body += "- " + r + "\n"
	}
	if err := os.WriteFile(filepath.Join(dir, slug+".md"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func similarRun(t *testing.T, vars map[string]string, client fakeHTTP, args ...string) (similar.Result, result) {
	t.Helper()
	r := runWith(t, vars, client, append([]string{"similar"}, args...)...)
	var res similar.Result
	if r.code == exitOK {
		if err := json.Unmarshal([]byte(r.stdout), &res); err != nil {
			t.Fatalf("%v\n%s", err, r.stdout)
		}
	}
	return res, r
}

func matchIDs(res similar.Result) []string {
	out := []string{}
	for _, m := range res.Results {
		out = append(out, m.ID)
	}
	return out
}

func acmeWorkspace(t *testing.T) map[string]string {
	t.Helper()
	vars := newWorkspace(t, searchPrefs)
	savePosting(t, vars, seedSlug, "Data Scientist", "Acme", "https://boards.greenhouse.io/acme/jobs/999",
		"Amsterdam, NL", "Python", "Survival models")
	return vars
}

// The employer's own board comes first, then the enabled sources; every
// score is explained, and two runs print the same bytes.
func TestSimilarCommand(t *testing.T) {
	vars := acmeWorkspace(t)
	res, r := similarRun(t, vars, similarBoards, seedSlug)
	if r.code != exitOK {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}
	want := []string{"greenhouse-board:123", "remotive:7000001"}
	if got := matchIDs(res); !reflect.DeepEqual(got, want) {
		t.Fatalf("results = %v, want %v\n%s", got, want, r.stdout)
	}
	assertExplained(t, res.Results[0], res.Results[1])
	if res.PagesChecked != 2 || res.Seed.Title != "Data Scientist" || len(res.Seed.Skills) != 2 ||
		!strings.Contains(strings.Join(res.Notices, "\n"), "adzuna: skipped: CADDIE_ADZUNA_APP_ID") {
		t.Errorf("output: %s", r.stdout)
	}
	if _, again := similarRun(t, vars, similarBoards, seedSlug); again.stdout != r.stdout {
		t.Errorf("a second run differs:\n%s\n%s", r.stdout, again.stdout)
	}
	if _, err := os.Stat(filepath.Join(vars["CADDIE_WORKSPACE"], ".caddie", memory.LastSearchFile)); err != nil {
		t.Errorf("results not remembered: %v", err)
	}
	res, _ = similarRun(t, vars, similarBoards, seedSlug, "--limit", "1")
	if got := matchIDs(res); !reflect.DeepEqual(got, want[:1]) {
		t.Errorf("--limit 1: %v", got)
	}
}

// assertExplained checks the employer's job and the job board's one.
func assertExplained(t *testing.T, own, board *similar.Match) {
	t.Helper()
	points := similar.Points{Title: 50, Skills: 10, Location: 10}
	if !own.SameEmployer || own.Points != points || own.Score != 70 || own.Availability != "open" ||
		!reflect.DeepEqual(own.Matched.Skills, []string{"python", "survival models"}) || own.Summary != "" {
		t.Errorf("top = %+v", own)
	}
	if board.SameEmployer || board.Availability != "unconfirmed" || board.Evidence == "" {
		t.Errorf("job board result = %+v", board)
	}
}

func TestSimilarHidesRejected(t *testing.T) {
	vars := acmeWorkspace(t)
	similarRun(t, vars, similarBoards, seedSlug)
	r := runWith(t, vars, similarBoards, "seen", "add", "greenhouse-board:123", "--rejected")
	if r.code != exitOK || !strings.Contains(r.stdout, `"unknown": []`) {
		t.Fatalf("seen add: %+v", r)
	}
	res, _ := similarRun(t, vars, similarBoards, seedSlug)
	if got := matchIDs(res); !reflect.DeepEqual(got, []string{"remotive:7000001"}) || res.HiddenSeen != 1 {
		t.Errorf("rejected job not hidden: %v, hidden %d", got, res.HiddenSeen)
	}
	res, _ = similarRun(t, vars, similarBoards, seedSlug, "--include-seen")
	if len(res.Results) != 2 || res.HiddenSeen != 0 {
		t.Errorf("--include-seen: %v, hidden %d", matchIDs(res), res.HiddenSeen)
	}
}

func TestSimilarExitCodes(t *testing.T) {
	vars := acmeWorkspace(t)
	if _, r := similarRun(t, vars, similarBoards, "no-such-posting"); r.code != exitNotFound ||
		!strings.Contains(r.stderr, "no-such-posting.md") {
		t.Errorf("unknown slug: %+v", r)
	}
	// Every listing answers 404.
	if _, r := similarRun(t, vars, fakeHTTP{}, seedSlug); r.code != exitExternal ||
		!strings.Contains(r.stderr, "every source failed") {
		t.Errorf("every source failed: %+v", r)
	}
}
