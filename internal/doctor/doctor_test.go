package doctor

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/document"
)

const minimalPrefs = "apply: {follow_up_days: 14}\n"

// newWorkspace builds a complete workspace in a temp dir with the fixture
// history, the given preferences and any history file overrides.
func newWorkspace(t *testing.T, prefs string, history map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for _, d := range []string{
		"postings",
		"applied",
		"resumes",
		"cover-letters",
		"emails",
		"reviews",
		"findings",
		"briefings",
		"history",
	} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	src := "../../testdata/history"
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"preferences.yml": prefs}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(src, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[filepath.Join("history", e.Name())] = string(data)
	}
	for name, content := range history {
		files[filepath.Join("history", name)] = content
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// run runs every check with a quarto that renders, when found.
func run(root string, found bool) Report {
	return Run(options(root, found, &fakeQuarto{pdf: []byte("%PDF-fake")}))
}

// options fakes the environment: root as the workspace, every tool found
// under /usr/bin (or none) and q as quarto.
func options(root string, found bool, q *fakeQuarto) Options {
	return Options{
		DotEnv: filepath.Join(root, "absent.env"),
		Lookup: func(k string) (string, bool) {
			if k == "CADDIE_WORKSPACE" {
				return root, true
			}
			return "", false
		},
		LookPath: func(f string) (string, error) {
			if found {
				return "/usr/bin/" + f, nil
			}
			return "", errors.New("not found")
		},
		Quarto: func(bin string) document.Quarto { q.bin = bin; return q },
	}
}

func status(r Report, name string) Check {
	for _, c := range r.Checks {
		if c.Name == name {
			return c
		}
	}
	return Check{}
}

func TestHealthy(t *testing.T) {
	r := run(newWorkspace(t, minimalPrefs, nil), true)
	if !r.OK {
		t.Fatalf("expected healthy: %+v", r.Checks)
	}
	for _, name := range []string{"config", "workspace", "preferences", "history", "quarto", "pdftotext"} {
		if c := status(r, name); c.Status != StatusOK {
			t.Errorf("%s: %+v", name, c)
		}
	}
}

// A healthy workspace needs no tool: without Quarto (or Docker) doctor
// only warns, and it runs none of the browser checks of v2 (ADR 0033).
func TestMissingToolsAreWarnings(t *testing.T) {
	r := run(newWorkspace(t, minimalPrefs, nil), false)
	if !r.OK || status(r, "quarto").Status != StatusWarn || status(r, "pdftotext").Status != StatusWarn {
		t.Errorf("a missing quarto must warn, not fail: %+v", r.Checks)
	}
	var names []string
	for _, c := range r.Checks {
		names = append(names, c.Name)
	}
	want := []string{"config", "workspace", "preferences", "answers", "history", "quarto", "pdftotext",
		"pay_scales"}
	if !slices.Equal(names, want) {
		t.Errorf("checks %q, want %q", names, want)
	}
}

func TestMalformedHistoryFails(t *testing.T) {
	root := newWorkspace(t, minimalPrefs, map[string]string{"employment.md": "## Employment\n\n### Analyst\nOrg\n"})
	c := status(run(root, true), "history")
	if c.Status != StatusFail || !strings.Contains(c.Message, "employment.md:3:") {
		t.Errorf("got %+v", c)
	}
}

func TestMissingDirsAndPreferences(t *testing.T) {
	root := newWorkspace(t, minimalPrefs, nil)
	for _, p := range []string{"reviews", "preferences.yml"} {
		if err := os.Remove(filepath.Join(root, p)); err != nil {
			t.Fatal(err)
		}
	}
	r := run(root, true)
	if r.OK || !strings.Contains(status(r, "workspace").Message, "reviews") {
		t.Errorf("workspace: %+v", status(r, "workspace"))
	}
	if c := status(r, "preferences"); c.Status != StatusFail || !strings.Contains(c.Message, "preferences.example.yml") {
		t.Errorf("preferences: %+v", c)
	}
}

func TestBadConfigStops(t *testing.T) {
	root := t.TempDir()
	dotenv := filepath.Join(root, ".env")
	if err := os.WriteFile(dotenv, []byte("CADDIE_LOG_LEVEL=loud\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := Run(Options{DotEnv: dotenv, Lookup: func(string) (string, bool) { return "", false }})
	if r.OK || len(r.Checks) != 1 || status(r, "config").Status != StatusFail {
		t.Errorf("got %+v", r)
	}
}

// Doctor warns until a scale is downloaded, and never fails for it.
func TestPayScalesCheck(t *testing.T) {
	root := newWorkspace(t, minimalPrefs, nil)
	for to, from := range map[string]string{"pay-scales": "../../pay-scales", ".caddie": ""} {
		if from != "" {
			if err := os.CopyFS(filepath.Join(root, to), os.DirFS(from)); err != nil {
				t.Fatal(err)
			}
		}
	}
	r := run(root, true)
	if c := status(r, "pay_scales"); !r.OK || c.Status != StatusWarn ||
		!strings.Contains(c.Message, "caddie scales fetch") {
		t.Errorf("nothing downloaded: %+v", c)
	}
	dir := filepath.Join(root, ".caddie", "pay-scales")
	if err := os.CopyFS(dir, os.DirFS("../../testdata/scales/fetched")); err != nil {
		t.Fatal(err)
	}
	if c := status(run(root, true), "pay_scales"); c.Status != StatusOK || !strings.Contains(c.Message, "4 of 4") {
		t.Errorf("downloaded: %+v", c)
	}
}

func TestAnswersCheck(t *testing.T) {
	root := newWorkspace(t, minimalPrefs, nil)
	if c := status(run(root, true), "answers"); c.Status != StatusWarn || !strings.Contains(c.Message, "caddie init") {
		t.Errorf("missing answers.yml: %+v", c)
	}
	path := filepath.Join(root, "answers.yml")
	for content, want := range map[string]Status{"global:\n  k: v\n": StatusOK, "global: [x]\n": StatusFail} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if c := status(run(root, true), "answers"); c.Status != want {
			t.Errorf("%q: %+v", content, c)
		}
	}
}
