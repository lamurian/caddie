package fit

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Dir is the directory in the state directory (`.caddie/`) that holds one
// saved result per posting.
const Dir = "fit"

func path(stateDir, slug string) string {
	return filepath.Join(stateDir, Dir, slug+".json")
}

// Save writes r to <stateDir>/fit/<slug>.json, replacing an earlier result
// in one step.
func Save(stateDir string, r Result) error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Join(stateDir, Dir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp := path(stateDir, r.Slug) + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path(stateDir, r.Slug))
}

// Load reads the saved result for slug, which must be a posting slug. A
// posting that was never evaluated is ErrNotFound.
func Load(stateDir, slug string) (Result, error) {
	var r Result
	data, err := os.ReadFile(path(stateDir, slug))
	if errors.Is(err, fs.ErrNotExist) {
		return r, fmt.Errorf("%w for %q: run `caddie fit %s --table <file>`", ErrNotFound, slug, slug)
	}
	if err != nil {
		return r, err
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return r, fmt.Errorf("%w: %s: %v", ErrMalformed, path(stateDir, slug), err)
	}
	return r, nil
}
