package briefing

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lamurian/caddie/internal/config"
	"github.com/lamurian/caddie/internal/fit"
	"github.com/lamurian/caddie/internal/salary"
	"github.com/lamurian/caddie/internal/workspace"
)

const (
	testSlug = "health-data-lead-at-globex-institute"
	today    = "2026-10-28"
	fixtures = "../../testdata/briefing/"
	// The shipped recipes and fictional fetched scales.
	testRecipes = "../../pay-scales/sources"
	testScales  = "../../testdata/scales/fetched"
)

// offline answers every request with 404: no test touches the network.
type offline struct{}

func (offline) Do(req *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody, Request: req}, nil
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func put(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

// age dates a file n hours back, so that what follows is newer.
func age(t *testing.T, path string, hours int) {
	t.Helper()
	at := time.Now().Add(-time.Duration(hours) * time.Hour)
	if err := os.Chtimes(path, at, at); err != nil {
		t.Fatal(err)
	}
}

// fixture is a workspace with the fictional posting and findings, and the
// results `caddie fit` and `caddie salary` would save for them.
func fixture(t *testing.T) Options {
	t.Helper()
	root := t.TempDir()
	layout := workspace.New(config.Config{Workspace: root, StateDir: ".caddie"})
	file := filepath.Join(root, "postings", testSlug+".md")
	put(t, file, read(t, fixtures+"posting.md"))
	age(t, file, 1)
	put(t, filepath.Join(root, "findings", "globex-institute.md"), read(t, fixtures+"findings.md"))
	prefs, err := config.ParsePreferences("preferences.yml", read(t, fixtures+"preferences.fixture.yml"))
	if err != nil {
		t.Fatal(err)
	}
	saveResults(t, layout)
	return Options{Layout: layout, Slug: testSlug, Today: today, Preferences: prefs,
		Company: "globex-institute"}
}

func saveResults(t *testing.T, layout workspace.Layout) {
	t.Helper()
	table, err := fit.Parse("table.yml", read(t, fixtures+"table.yml"))
	if err != nil {
		t.Fatal(err)
	}
	corpus, err := fit.NewCorpus("../../testdata/history", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := fit.Save(layout.State, fit.Evaluate(testSlug, today, table, corpus)); err != nil {
		t.Fatal(err)
	}
	p, _, err := workspace.ParsePosting("posting.md", read(t, fixtures+"posting.md"))
	if err != nil {
		t.Fatal(err)
	}
	report, err := salary.Build(context.Background(), salary.Input{Posting: p, Today: today,
		ScaleDir: t.TempDir(), Client: offline{}})
	if err != nil {
		t.Fatal(err)
	}
	if err := salary.Save(layout.State, report); err != nil {
		t.Fatal(err)
	}
}

// brief runs Run and returns the result and the page.
func brief(t *testing.T, o Options) (Result, string) {
	t.Helper()
	res, err := Run(o)
	if err != nil {
		t.Fatal(err)
	}
	return res, string(read(t, filepath.Join(o.Layout.Root, res.Path)))
}

func contains(t *testing.T, page string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(page, w) {
			t.Errorf("missing %q in:\n%s", w, page)
		}
	}
}

// refused runs Run over an edited page and checks it was left alone.
func refused(t *testing.T, o Options, page, why string) {
	t.Helper()
	path := filepath.Join(o.Layout.Root, "briefings", o.Slug+".md")
	put(t, path, []byte(page))
	_, err := Run(o)
	if !errors.Is(err, ErrSlot) || !strings.Contains(err.Error(), why) {
		t.Errorf("want a refusal naming %q, got %v", why, err)
	}
	if got := string(read(t, path)); got != page {
		t.Errorf("a refused page was rewritten:\n%s", got)
	}
}
