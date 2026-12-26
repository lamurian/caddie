package harness

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestNewHoldsOnlyFictionalState(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "bin")
	write(t, bin, "#!/bin/sh\n")
	ws := filepath.Join(t.TempDir(), "ws")
	if err := New(repo, ws, &Binaries{Caddie: bin, Shim: bin}); err != nil {
		t.Fatal(err)
	}
	read := func(path string) string {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if read(filepath.Join(ws, "history", "about.md")) != read(filepath.Join(repo, "testdata/history/about.md")) {
		t.Error("history/ must be the fictional one")
	}
	var records []string
	for _, dir := range []string{"postings", "resumes", "findings", "applied"} {
		err := filepath.WalkDir(filepath.Join(ws, dir), func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && d.Name() != "README.md" && d.Name() != ".gitignore" {
				records = append(records, d.Name())
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(records, []string{"senior-analyst-at-initech-research.md"}) {
		t.Errorf("records %v: only the seeded one may be there", records)
	}
	if !strings.Contains(read(filepath.Join(ws, "bin", "caddie")), "harnesscheck\" shim") {
		t.Error("bin/caddie must go through the shim")
	}
	if files, err := changed(ws); err != nil || len(files) != 0 {
		t.Errorf("a new workspace has no changes: %v %v", files, err)
	}
}

func TestNewRefuses(t *testing.T) {
	full := t.TempDir()
	write(t, filepath.Join(full, "x"), "x")
	for name, dir := range map[string]string{
		"not empty": full, "inside the repository": filepath.Join(repo, "tmp-ws"), "the repository": repo,
	} {
		if err := New(repo, dir, nil); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestRunErrors(t *testing.T) {
	if err := Run(t.TempDir(), All, []string{"true"}, quiet); err == nil {
		t.Error("not a workspace: want an error")
	}
}

// Every scenario has its prompt, and no prompt names a command: the skill
// must find the way.
func TestPrompts(t *testing.T) {
	scenarios, err := LoadExpected(repo)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, s := range scenarios {
		ids = append(ids, s.ID+".txt")
		prompt, err := Prompt(repo, s.ID)
		if err != nil {
			t.Fatal(err)
		}
		lower := strings.ToLower(prompt)
		for _, hint := range []string{"caddie", "skill", "posting save", "--"} {
			if strings.Contains(lower, hint) {
				t.Errorf("%s: the prompt hints at %q", s.ID, hint)
			}
		}
	}
	files, err := filepath.Glob(filepath.Join(repo, promptDir, "*.txt"))
	if err != nil || len(files) != len(ids) {
		t.Errorf("%d prompts for %d scenarios (%v)", len(files), len(ids), err)
	}
}

func TestInOrder(t *testing.T) {
	order := [][]string{{"a", "b", "c"}}
	for _, c := range []struct {
		steps []string
		want  bool
	}{{[]string{"a", "b", "c"}, true}, {[]string{"a", "c"}, true}, {[]string{"b", "a"}, false}, {nil, true}} {
		if got := inOrder(order, c.steps); got != c.want {
			t.Errorf("%v: %v", c.steps, got)
		}
	}
}
