package harness

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// trees are copied whole from the repository into a fixture workspace.
var trees = []string{".agents", "portals", "pay-scales", "schemas", "templates"}

// emptyDirs are the workspace directories: only their README and .gitignore
// are copied, never what the user has in them.
var emptyDirs = []string{
	"postings", "applied", "manual", "resumes", "cover-letters", "emails",
	"reviews", "findings", "briefings",
}

// seed maps the fictional fixtures to their place in the workspace. They
// carry other names in the repository because git ignores the real ones.
var seed = map[string]string{
	"testdata/harness/preferences.fixture.yml": "preferences.yml",
	"testdata/harness/answers.fixture.yml":     "answers.yml",
	"testdata/harness/portal.fixture.yml":      "portals/globex-health.yml",
	"testdata/harness/applied.fixture.md":      "applied/senior-analyst-at-initech-research.md",
	"testdata/harness/outcomes.fixture.jsonl":  ".caddie/outcomes.jsonl",
}

// wrapper is bin/caddie.
const wrapper = `#!/bin/sh
# Records every call for the harness check, then runs the real binary.
ws=$(cd "$(dirname "$0")/.." && pwd) || exit 9
exec "$ws/.harness/harnesscheck" shim "$ws" "$@"
`

// Binaries are the built programs a fixture workspace runs.
type Binaries struct{ Caddie, Shim string }

// Build compiles both programs of the repository into dir.
func Build(repo, dir string) (Binaries, error) {
	b := Binaries{Caddie: filepath.Join(dir, "caddie"), Shim: filepath.Join(dir, "harnesscheck")}
	for bin, pkg := range map[string]string{b.Caddie: "./cmd/caddie", b.Shim: "./cmd/harnesscheck"} {
		cmd := exec.Command("go", "build", "-o", bin, pkg)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			return b, fmt.Errorf("go build %s: %w\n%s", pkg, err, out)
		}
	}
	return b, nil
}

// New makes a fixture workspace in dir, which must be empty or absent and
// outside the repository, so that no harness reads the repository's files.
// bin are the programs to install; nil builds them from the repository.
func New(repo, dir string, bin *Binaries) error {
	repo, err := filepath.Abs(repo)
	if err != nil {
		return err
	}
	ws, err := emptyDir(repo, dir)
	if err != nil {
		return err
	}
	if err := fill(repo, ws); err != nil {
		return err
	}
	if err := install(repo, ws, bin); err != nil {
		return err
	}
	if err := writeInfo(repo, ws); err != nil {
		return err
	}
	return remember(ws)
}

func emptyDir(repo, dir string) (string, error) {
	ws, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if rel, err := filepath.Rel(repo, ws); err == nil && rel != ".." &&
		!strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%s is inside the repository: choose a directory outside it", dir)
	}
	entries, err := os.ReadDir(ws)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	if len(entries) > 0 {
		return "", fmt.Errorf("%s is not empty", dir)
	}
	return ws, os.MkdirAll(ws, 0o700)
}

func fill(repo, ws string) error {
	for _, tree := range trees {
		if err := copyTree(filepath.Join(repo, tree), filepath.Join(ws, tree)); err != nil {
			return err
		}
	}
	files := map[string]string{"AGENTS.md": "AGENTS.md"}
	for _, dir := range emptyDirs {
		files[dir+"/README.md"] = dir + "/README.md"
		files[dir+"/.gitignore"] = dir + "/.gitignore"
	}
	for from, to := range seed {
		files[from] = to
	}
	for from, to := range files {
		if err := copyFile(filepath.Join(repo, from), filepath.Join(ws, to)); err != nil {
			return err
		}
	}
	// Fictional pay scales where `caddie scales fetch` puts the real ones,
	// so a run needs no network.
	err := copyTree(filepath.Join(repo, "testdata", "scales", "fetched"),
		filepath.Join(ws, ".caddie", "pay-scales"))
	if err != nil {
		return err
	}
	// The fictional history only: never the repository's history/.
	return copyTree(filepath.Join(repo, "testdata", "history"), filepath.Join(ws, "history"))
}

func install(repo, ws string, bin *Binaries) error {
	private := filepath.Join(ws, privateDir)
	for _, dir := range []string{filepath.Join(private, "transcripts"), filepath.Join(ws, "bin")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	if bin == nil {
		built, err := Build(repo, private)
		if err != nil {
			return err
		}
		bin = &built
	}
	for from, name := range map[string]string{bin.Caddie: "caddie", bin.Shim: "harnesscheck"} {
		to := filepath.Join(private, name)
		if from == to {
			continue
		}
		if err := copyFile(from, to); err != nil {
			return err
		}
		if err := os.Chmod(to, 0o700); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(ws, "bin", "caddie"), []byte(wrapper), 0o700)
}

func writeInfo(repo, ws string) error {
	info := Info{Repo: repo, Commit: "unknown", Date: time.Now().Format(time.DateOnly)}
	cmd := exec.Command("git", "-C", repo, "describe", "--always", "--dirty")
	if out, err := cmd.Output(); err == nil {
		info.Commit = strings.TrimSpace(string(out))
	}
	data, err := json.Marshal(info)
	if err != nil {
		return err
	}
	return os.WriteFile(infoPath(ws), data, 0o600)
}

func copyFile(from, to string) error {
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
		return err
	}
	return os.WriteFile(to, data, 0o600)
}

func copyTree(from, to string) error {
	return filepath.WalkDir(from, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		return copyFile(path, filepath.Join(to, rel))
	})
}
