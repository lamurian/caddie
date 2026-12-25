package outcome

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/lamurian/caddie/internal/fit"
	"github.com/lamurian/caddie/internal/workspace"
)

const (
	slug  = "analyst-at-initech"
	today = "2026-10-28"
)

// newWS builds an empty workspace with the lifecycle directories.
func newWS(t *testing.T) workspace.Layout {
	t.Helper()
	root := t.TempDir()
	for _, d := range []string{workspace.DirPostings, workspace.DirApplied, workspace.DirManual,
		workspace.DirResumes, workspace.DirCoverLetters, workspace.DirEmails} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return workspace.Layout{Root: root, State: filepath.Join(root, ".caddie")}
}

func write(t *testing.T, l workspace.Layout, name, content string) {
	t.Helper()
	path := filepath.Join(l.Root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// post writes <dir>/<name>.md with the given status and applied_at.
func post(t *testing.T, l workspace.Layout, dir, name string, status workspace.Status, appliedAt string) {
	t.Helper()
	p := workspace.Posting{Slug: name, Title: "Analyst", Company: "Initech", Status: status, AppliedAt: appliedAt}
	write(t, l, dir+"/"+name+".md", string(p.Frontmatter())+"\nBody.\n")
}

func bandsFor(t *testing.T, l workspace.Layout, name string) {
	t.Helper()
	r := fit.Result{Slug: name, NextRound: fit.Competitive, Acceptance: fit.Stretch}
	if err := fit.Save(l.State, r); err != nil {
		t.Fatal(err)
	}
}

func request(name string, stage Stage) Request {
	return Request{Slug: name, Stage: stage, Today: today, FollowUpDays: 14}
}

// files maps every file under the workspace to its content.
func files(t *testing.T, l workspace.Layout) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(l.Root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(l.Root, path)
		out[filepath.ToSlash(rel)] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
