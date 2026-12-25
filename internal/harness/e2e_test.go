package harness

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const repo = "../.."

var quiet = Stdio{Out: io.Discard, Err: io.Discard}

// fixtureRun makes a workspace and lets the stand-in answer every prompt.
func fixtureRun(t *testing.T, bin *Binaries, mode string) string {
	t.Helper()
	ws := filepath.Join(t.TempDir(), "ws")
	if err := New(repo, ws, bin); err != nil {
		t.Fatal(err)
	}
	t.Setenv(standinVar, mode)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err := Run(ws, All, []string{self, promptMark}, quiet); err != nil {
		t.Fatal(err)
	}
	return ws
}

// TestStandin runs the fixed prompts through the real binary, so that
// expected.yml and the fixtures cannot drift from what caddie does.
func TestStandin(t *testing.T) {
	bin, err := Build(repo, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// The fixtures make caddie request nothing; a request would fail here.
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:1")
	// The user's settings must not reach a run.
	t.Setenv("CADDIE_WORKSPACE", t.TempDir())
	scenarios, err := LoadExpected(repo)
	if err != nil {
		t.Fatal(err)
	}
	good := fixtureRun(t, &bin, "follow")
	report, pass, err := Compare(scenarios, []string{good, fixtureRun(t, &bin, "follow")})
	if err != nil || !pass {
		t.Fatalf("two faithful runs must pass: pass=%v err=%v\n%s", pass, err, report)
	}
	report, pass, err = Compare(scenarios, []string{good, fixtureRun(t, &bin, skipVerify)})
	if err != nil || pass {
		t.Fatalf("a run without verify must not pass: pass=%v err=%v", pass, err)
	}
	for _, want := range []string{"| documents | pass | FAIL | DIFFER |", "missing verify",
		"resume never verified"} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
}
