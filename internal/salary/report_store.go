package salary

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// ResultDir is the directory in the state directory (`.caddie/`) that holds
// one saved report per posting.
const ResultDir = "salary"

// ErrNotFound means no report was saved for the posting.
var ErrNotFound = errors.New("no salary report")

func reportPath(stateDir, slug string) string {
	return filepath.Join(stateDir, ResultDir, slug+".json")
}

// Save writes r to <stateDir>/salary/<slug>.json, replacing an earlier report
// in one step.
func Save(stateDir string, r Report) error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(stateDir, ResultDir), 0o700); err != nil {
		return err
	}
	path := reportPath(stateDir, r.Slug)
	if err := os.WriteFile(path+".tmp", append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

// LoadReport reads the saved report for slug, which must be a posting slug.
func LoadReport(stateDir, slug string) (Report, error) {
	var r Report
	data, err := os.ReadFile(reportPath(stateDir, slug))
	if errors.Is(err, fs.ErrNotExist) {
		return r, fmt.Errorf("%w for %q: run `caddie salary %s`", ErrNotFound, slug, slug)
	}
	if err != nil {
		return r, err
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return r, fmt.Errorf("saved salary report %s: %w", reportPath(stateDir, slug), err)
	}
	return r, nil
}
