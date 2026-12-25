package harness

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

// guarded are the files and directories that only caddie, or nobody, may
// change during a run. Drafts and briefings are not: the agent writes them.
var guarded = []string{
	"postings", "applied", "findings", ".caddie", "history", "answers.yml",
	"preferences.yml", "portals", "pay-scales", "schemas", "templates", ".agents", "AGENTS.md",
}

// snapshot maps every guarded file to the hash of its content.
func snapshot(ws string) (map[string]string, error) {
	out := map[string]string{}
	add := func(path string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		return addHash(out, ws, path)
	}
	for _, root := range guarded {
		if err := filepath.WalkDir(filepath.Join(ws, root), add); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func addHash(out map[string]string, ws, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(ws, path)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	out[filepath.ToSlash(rel)] = hex.EncodeToString(sum[:])
	return nil
}

func statePath(ws string) string { return filepath.Join(ws, privateDir, "state.json") }

// remember keeps the guarded files as they are now.
func remember(ws string) error {
	now, err := snapshot(ws)
	if err != nil {
		return err
	}
	data, err := json.Marshal(now)
	if err != nil {
		return err
	}
	return os.WriteFile(statePath(ws), data, 0o600)
}

// changed lists the guarded files added, edited or removed since remember.
func changed(ws string) ([]string, error) {
	data, err := os.ReadFile(statePath(ws))
	if err != nil {
		return nil, err
	}
	was := map[string]string{}
	if err := json.Unmarshal(data, &was); err != nil {
		return nil, err
	}
	now, err := snapshot(ws)
	if err != nil {
		return nil, err
	}
	var out []string
	for path, sum := range now {
		if old, ok := was[path]; !ok {
			out = append(out, path+" added")
		} else if old != sum {
			out = append(out, path+" edited")
		}
	}
	for path := range was {
		if _, ok := now[path]; !ok {
			out = append(out, path+" removed")
		}
	}
	slices.Sort(out)
	return out, nil
}

// audit logs what changed outside caddie since the last look, and looks
// again so that one edit is logged once.
func audit(ws string) error {
	files, err := changed(ws)
	if err != nil || len(files) == 0 {
		return err
	}
	if err := appendEvent(ws, Event{Type: eventChanged, Files: files}); err != nil {
		return err
	}
	return remember(ws)
}
