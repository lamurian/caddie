package source

import (
	"context"
	"errors"
	"strings"
	"testing"
)

const (
	greenhouseBadURL = "https://boards-api.greenhouse.io/v1/boards/nosuchco/jobs?content=true"
	leverBadURL      = "https://api.lever.co/v0/postings/nosuchco?mode=json"
)

var boardCases = []struct {
	name, bad, good, file, notice string
	src                           func(Doer) Source
}{
	{"greenhouse", greenhouseBadURL, greenhouseURL, "greenhouse-acme.json",
		"greenhouse-board: board nosuchco skipped: HTTP 404 — check the slug in sources.greenhouse_boards",
		func(c Doer) Source { return &greenhouse{client: c, boards: []string{"nosuchco", "acme"}} }},
	{"lever", leverBadURL, leverURL, "lever-globex.json",
		"lever-board: board nosuchco skipped: HTTP 404 — check the slug in sources.lever_boards",
		func(c Doer) Source { return &lever{client: c, boards: []string{"nosuchco", "globex"}} }},
}

// One unknown board (HTTP 404) is skipped with a notice; the good board's
// jobs are still returned and the source does not count as failed.
func TestBadBoardIsSkippedAlone(t *testing.T) {
	for _, c := range boardCases {
		t.Run(c.name, func(t *testing.T) {
			fake := newFake(t, map[string]string{c.good: c.file})
			jobs, notices, ok := Collect(context.Background(), c.src(fake), nil)
			if !ok || len(jobs) == 0 || len(fake.calls) != 2 || fake.calls[0] != c.bad {
				t.Errorf("%d jobs from %d calls, want the good board's jobs", len(jobs), len(fake.calls))
			}
			if len(notices) != 1 || notices[0] != c.notice {
				t.Errorf("notices = %q, want %q", notices, c.notice)
			}
		})
	}
}

// When every board fails the source fails.
func TestEveryBoardFailingFailsSource(t *testing.T) {
	for _, c := range boardCases {
		t.Run(c.name, func(t *testing.T) {
			fake := newFake(t, map[string]string{c.good: "!err"})
			_, err := c.src(fake).Search(context.Background(), nil)
			jobs, notices, ok := Collect(context.Background(), c.src(fake), nil)
			if !errors.Is(err, ErrFetch) || ok || len(jobs) != 0 {
				t.Fatalf("got %d jobs, ok %v, err %v", len(jobs), ok, err)
			}
			for _, want := range []string{"every board failed", "board nosuchco skipped: HTTP 404",
				"connection refused"} {
				if len(notices) != 1 || !strings.Contains(notices[0], want) {
					t.Errorf("notices = %q, want %q", notices, want)
				}
			}
		})
	}
}

// A board failure that is not a 404 keeps its redacted cause, no query.
func TestBoardErrorHidesQuery(t *testing.T) {
	fake := newFake(t, map[string]string{greenhouseURL: "!err"})
	g := &greenhouse{client: fake, boards: []string{"acme"}}
	_, err := g.Search(context.Background(), nil)
	if err == nil || strings.Contains(err.Error(), "content=true") || !strings.Contains(err.Error(), "connection refused") {
		t.Errorf("got %v", err)
	}
}
