package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"

	"github.com/lamurian/caddie/internal/setup"
	"github.com/lamurian/caddie/internal/workspace"
)

const validateUsage = "want `validate`, `validate about`, `validate preferences` or `validate answers`"

// cmdValidate checks history/about.md, preferences.yml and
// answers.yml with the loaders every
// command uses (schemas/ documents the same rules for editors). It prints
// one ok/fail line per file, then a note per removed preferences key (which
// does not change the exit code); a missing file or bad preferences exits 3,
// a malformed about.md or answers.yml exits 4.
func cmdValidate(args []string, e env) error {
	pos, err := parseArgs(newFlags("validate", e), args)
	if err != nil {
		return err
	}
	if len(pos) > 1 {
		return usageErr(validateUsage)
	}
	which := ""
	if len(pos) == 1 {
		which = pos[0]
	}
	if known := []string{"", setup.FileAbout, setup.FilePreferences, setup.FileAnswers}; !slices.Contains(known, which) {
		return usageErr("unknown file %q: %s", which, validateUsage)
	}
	_, layout, err := loadLayout(e)
	if err != nil {
		return err
	}
	var errs []error
	for _, c := range checks(layout) {
		if which != "" && which != c.name {
			continue
		}
		errs = append(errs, validateFile(e, c))
	}
	return errors.Join(errs...)
}

type fileCheck struct {
	name, path string
	check      func(string) error
}

func checks(l workspace.Layout) []fileCheck {
	return []fileCheck{
		{setup.FileAbout, filepath.Join(l.History(), "about.md"), setup.CheckAbout},
		{setup.FilePreferences, l.Preferences, setup.CheckPreferences},
		{setup.FileAnswers, l.Answers, setup.CheckAnswers},
	}
}

// validateFile checks one file, reports it and, for preferences, notes the
// keys that no longer do anything.
func validateFile(e env, c fileCheck) error {
	err := report(e, c.name, c.path, c.check(c.path))
	if err == nil && c.name == setup.FilePreferences {
		for _, note := range setup.Notices(c.path) {
			_, _ = fmt.Fprintf(e.stdout, "note %s: %s\n", c.name, note)
		}
	}
	return err
}

// report prints the ok or fail line for one file and passes err on.
func report(e env, name, path string, err error) error {
	status := "ok  "
	if err != nil {
		status = "fail"
	}
	_, _ = fmt.Fprintf(e.stdout, "%s %s: %s\n", status, name, filepath.Base(path))
	return err
}
