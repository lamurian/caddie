package doctor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/lamurian/caddie/internal/config"
	"github.com/lamurian/caddie/internal/document"
	"github.com/lamurian/caddie/internal/memory"
	"github.com/lamurian/caddie/internal/profile"
	"github.com/lamurian/caddie/internal/salary"
	"github.com/lamurian/caddie/internal/scales"
	"github.com/lamurian/caddie/internal/workspace"
)

// Status is the outcome of one check.
type Status string

// Check outcomes. Only StatusFail makes the report unhealthy.
const (
	StatusOK   Status = "ok"
	StatusWarn Status = "warn"
	StatusFail Status = "fail"
)

// Check is one line of the report.
type Check struct {
	Name    string `json:"name"`
	Status  Status `json:"status"`
	Message string `json:"message"`
}

// Report is the full doctor output.
type Report struct {
	OK     bool    `json:"ok"`
	Checks []Check `json:"checks"`
}

// Options carries the inputs, so tests can fake the environment.
type Options struct {
	DotEnv   string
	Lookup   config.LookupFunc
	LookPath func(file string) (string, error)
	// Quarto runs the quarto found at bin; nil runs it for real.
	Quarto func(bin string) document.Quarto
}

func (r *Report) add(name string, s Status, format string, args ...any) {
	r.Checks = append(r.Checks, Check{Name: name, Status: s, Message: fmt.Sprintf(format, args...)})
	if s == StatusFail {
		r.OK = false
	}
}

// Run performs every check it can. A config failure stops the run because
// every later check depends on the configuration.
func Run(opts Options) Report {
	r := Report{OK: true}
	cfg, err := config.Load(opts.DotEnv, opts.Lookup)
	if err != nil {
		r.add("config", StatusFail, "%v", err)
		return r
	}
	r.add("config", StatusOK, "settings loaded (workspace %s)", cfg.Workspace)
	layout := workspace.New(cfg)
	checkDirs(&r, layout)
	checkPreferences(&r, layout)
	checkAnswers(&r, layout)
	checkHistory(&r, layout)
	checkQuarto(&r, opts, cfg.QuartoBin)
	checkPDFToText(&r, opts)
	checkPayScales(&r, layout)
	return r
}

func checkDirs(r *Report, l workspace.Layout) {
	if missing := l.Missing(); len(missing) > 0 {
		r.add("workspace", StatusFail, "missing directories: %s: create them with mkdir",
			strings.Join(missing, ", "))
		return
	}
	r.add("workspace", StatusOK, "all workspace directories present")
}

func checkPreferences(r *Report, l workspace.Layout) {
	if _, err := config.LoadPreferences(l.Preferences); err != nil {
		r.add("preferences", StatusFail, "%v", err)
		return
	}
	r.add("preferences", StatusOK, "%s parsed", l.Preferences)
}

// checkAnswers warns while answers.yml is missing (the agent's first-run
// check or `caddie init` creates it) and fails when it is malformed.
func checkAnswers(r *Report, l workspace.Layout) {
	if _, err := os.Stat(l.Answers); err != nil {
		r.add("answers", StatusWarn, "%s not found: run caddie init", l.Answers)
		return
	}
	if _, err := memory.LoadAnswers(l.Answers); err != nil {
		r.add("answers", StatusFail, "%v", err)
		return
	}
	r.add("answers", StatusOK, "%s parsed", l.Answers)
}

func checkHistory(r *Report, l workspace.Layout) {
	p, err := profile.Load(l.History())
	if err != nil {
		r.add("history", StatusFail, "%v", err)
		return
	}
	r.add("history", StatusOK, "%s parsed: %d sections for %s", l.History(), len(p.Sections), p.Identity.Name)
}

// checkPayScales warns while no official scale is downloaded: without one,
// `caddie salary` has no pay scale figure.
func checkPayScales(r *Report, l workspace.Layout) {
	set := scales.Set{Recipes: l.Dir(salary.RecipeDir), Dir: filepath.Join(l.State, salary.FetchedDir)}
	have, published, err := set.Downloaded()
	switch {
	case err != nil:
		r.add("pay_scales", StatusWarn, "%v", err)
	case have == 0:
		r.add("pay_scales", StatusWarn, "no official pay scale is downloaded: run caddie scales fetch")
	default:
		r.add("pay_scales", StatusOK, "%d of %d official scales downloaded", have, published)
	}
}

// checkPDFToText warns when pdftotext is missing: only PDFs need it.
func checkPDFToText(r *Report, opts Options) {
	path, err := opts.LookPath("pdftotext")
	if err != nil {
		r.add("pdftotext", StatusWarn, "not found on PATH; linked PDFs are not read and most pay "+
			"scales cannot be fetched (install poppler-utils)")
		return
	}
	r.add("pdftotext", StatusOK, "found at %s", path)
}
