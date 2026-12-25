package source

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/config"
)

func names(srcs []Source) []string {
	var out []string
	for _, s := range srcs {
		out = append(out, s.Name())
	}
	return out
}

func allEnabled() config.Sources {
	return config.Sources{
		Adzuna:   config.Adzuna{Enabled: true, Countries: []string{"nl"}},
		Remotive: config.Toggle{Enabled: true}, Arbeitnow: config.Toggle{Enabled: true},
		GreenhouseBoards: []string{"acme"}, LeverBoards: []string{"globex"},
	}
}

func TestBuildEnabledSources(t *testing.T) {
	srcs, notices := Build(allEnabled(), Keys{"id", "key"}, nil, nil)
	if !reflect.DeepEqual(names(srcs), Names) || len(notices) != 0 {
		t.Errorf("all enabled: %v, notices %v", names(srcs), notices)
	}
}

// A disabled source, or missing Adzuna keys, is skipped with a notice.
func TestBuildSkipsWithNotice(t *testing.T) {
	cases := []struct {
		name   string
		prefs  func(*config.Sources)
		keys   Keys
		notice string
	}{
		{"adzuna keys missing", func(*config.Sources) {}, Keys{}, "adzuna: skipped: CADDIE_ADZUNA_APP_ID"},
		{"adzuna key half set", func(*config.Sources) {}, Keys{AdzunaAppID: "id"}, "CADDIE_ADZUNA_APP_KEY"},
		{"adzuna disabled", func(s *config.Sources) { s.Adzuna.Enabled = false }, Keys{"i", "k"},
			"adzuna: skipped: disabled in preferences.yml"},
		{"adzuna no countries", func(s *config.Sources) { s.Adzuna.Countries = nil }, Keys{"i", "k"},
			"sources.adzuna.countries"},
		{"remotive disabled", func(s *config.Sources) { s.Remotive.Enabled = false }, Keys{"i", "k"},
			"remotive: skipped: disabled"},
		{"arbeitnow disabled", func(s *config.Sources) { s.Arbeitnow.Enabled = false }, Keys{"i", "k"},
			"arbeitnow: skipped: disabled"},
		{"no greenhouse boards", func(s *config.Sources) { s.GreenhouseBoards = nil }, Keys{"i", "k"},
			"greenhouse-board: skipped: sources.greenhouse_boards is empty"},
		{"no lever boards", func(s *config.Sources) { s.LeverBoards = nil }, Keys{"i", "k"},
			"lever-board: skipped: sources.lever_boards is empty"},
	}
	for _, c := range cases {
		prefs := allEnabled()
		c.prefs(&prefs)
		srcs, notices := Build(prefs, c.keys, nil, nil)
		if len(notices) != 1 || !strings.Contains(notices[0], c.notice) {
			t.Errorf("%s: notices %v, want %q", c.name, notices, c.notice)
		}
		if len(srcs) != len(Names)-1 {
			t.Errorf("%s: %d sources, want %d", c.name, len(srcs), len(Names)-1)
		}
	}
}

type stubSource struct {
	name string
	jobs []Job
	err  error
}

func (s stubSource) Name() string { return s.name }
func (s stubSource) Search(context.Context, []string) ([]Job, error) {
	return s.jobs, s.err
}

func ids(jobs []Job) []string {
	out := []string{}
	for _, j := range jobs {
		out = append(out, j.ID)
	}
	return out
}

// Collect keeps a partial source's jobs beside its notices and reports a
// failed source as one notice.
func TestCollect(t *testing.T) {
	one := []Job{{ID: "a:1"}}
	cases := []struct {
		src     stubSource
		jobs    []string
		notices []string
		ok      bool
	}{
		{stubSource{name: "a", jobs: one}, []string{"a:1"}, nil, true},
		{stubSource{name: "b", jobs: one, err: &partial{notices: []string{"b: board x skipped"}}},
			[]string{"a:1"}, []string{"b: board x skipped"}, true},
		{stubSource{name: "c", err: errors.New("fetch failed: HTTP 500")},
			[]string{}, []string{"c: skipped: fetch failed: HTTP 500"}, false},
	}
	for _, c := range cases {
		jobs, notices, ok := Collect(context.Background(), c.src, nil)
		if !reflect.DeepEqual(ids(jobs), c.jobs) || !reflect.DeepEqual(notices, c.notices) || ok != c.ok {
			t.Errorf("%s: %v, %v, %v", c.src.name, ids(jobs), notices, ok)
		}
	}
}

// BoardOf reads the company board from a posting URL, and no other URL.
func TestBoardOf(t *testing.T) {
	lever := "0f8e7d6c-5b4a-4321-9876-0123456789ab"
	cases := map[string]BoardRef{
		"https://boards.greenhouse.io/acme/jobs/123":     {Source: Greenhouse, Board: "acme"},
		"https://jobs.lever.co/globex/" + lever:          {Source: Lever, Board: "globex"},
		"https://jobs.eu.lever.co/globex/" + lever:       {Source: Lever, Board: "globex", EU: true},
		"https://careers.example.org/job?id=1":           {},
		"https://boards.greenhouse.io/acme":              {},
		"https://evil.example.org/acme/jobs/123#x.lever": {},
	}
	for u, want := range cases {
		got, ok := BoardOf(u)
		if got != want || ok != (want != BoardRef{}) {
			t.Errorf("BoardOf(%s) = %+v, %v", u, got, ok)
		}
	}
}

// An EU Lever board is listed from the EU API.
func TestOpenBoard(t *testing.T) {
	fake := newFake(t, nil)
	_, _ = BoardRef{Source: Lever, Board: "globex", EU: true}.Open(fake).Search(context.Background(), nil)
	_, _ = BoardRef{Source: Greenhouse, Board: "acme"}.Open(fake).Search(context.Background(), nil)
	want := []string{"https://api.eu.lever.co/v0/postings/globex?mode=json",
		"https://boards-api.greenhouse.io/v1/boards/acme/jobs?content=true"}
	if !reflect.DeepEqual(fake.calls, want) {
		t.Errorf("calls = %v", fake.calls)
	}
}
