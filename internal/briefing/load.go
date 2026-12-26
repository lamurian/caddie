package briefing

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/lamurian/caddie/internal/finding"
	"github.com/lamurian/caddie/internal/fit"
	"github.com/lamurian/caddie/internal/outcome"
	"github.com/lamurian/caddie/internal/salary"
	"github.com/lamurian/caddie/internal/workspace"
)

// inputs is everything the page is built from.
type inputs struct {
	Options
	today    time.Time
	posting  workspace.Posting
	body     string
	fit      fit.Result
	pay      salary.Report
	findings finding.File
	timeZone string // of the deadline; "" when not known
	record   string // the user's own interview rate; "" until allowed
	state    string // the state directory, as a command would name it
	// outOfDate names the saved results older than the posting file.
	outOfDate []string
	raw       [][]byte // the input files, for checking slot numbers
}

func load(o Options) (inputs, error) {
	in := inputs{Options: o, outOfDate: []string{}, state: relative(o.Layout.Root, o.Layout.State)}
	var err error
	if in.today, err = time.Parse(time.DateOnly, o.Today); err != nil {
		return in, fmt.Errorf("today %q is not YYYY-MM-DD", o.Today)
	}
	path := filepath.Join(o.Layout.Dir(workspace.DirPostings), o.Slug+".md")
	data, err := os.ReadFile(path)
	if err != nil {
		return in, err
	}
	p, body, err := workspace.ParsePosting(path, data)
	if err != nil {
		return in, err
	}
	in.posting, in.body = p, string(body)
	if err := in.results(); err != nil {
		return in, err
	}
	if err := in.employer(); err != nil {
		return in, err
	}
	log, err := outcome.ReadLog(o.Layout.State)
	if err != nil {
		return in, err
	}
	in.record = log.Stats().Rate
	for _, portal := range o.Portals {
		if portal.Org == in.pay.Job.Portal {
			in.timeZone = portal.DeadlineTZ
		}
	}
	return in, in.sources(path, data)
}

// results reads what `caddie fit` and `caddie salary` saved. Both are
// needed; the error names every command still to run.
func (in *inputs) results() error {
	var fitErr, payErr error
	in.fit, fitErr = fit.Load(in.Layout.State, in.Slug)
	if errors.Is(fitErr, fit.ErrNotFound) {
		fitErr = fmt.Errorf("%w for %q: run `caddie fit %s --table -`", fit.ErrNotFound, in.Slug, in.Slug)
	}
	in.pay, payErr = salary.LoadReport(in.Layout.State, in.Slug)
	if fitErr != nil && payErr != nil {
		return fmt.Errorf("%w; %w", fitErr, payErr)
	}
	return errors.Join(fitErr, payErr)
}

// employer reads the findings file; none is simply no findings.
func (in *inputs) employer() error {
	if in.Company == "" {
		return nil
	}
	path := finding.Path(in.Layout.Dir(workspace.DirFindings), in.Company)
	var err error
	in.findings, err = finding.Load(path, in.today)
	return err
}

// sources keeps the raw input files and notes which saved results are older
// than the posting file.
func (in *inputs) sources(posting string, data []byte) error {
	in.raw = [][]byte{data}
	changed, err := os.Stat(posting)
	if err != nil {
		return err
	}
	for _, r := range [][2]string{{"fit", fit.Dir}, {"salary", salary.ResultDir}} {
		path := filepath.Join(in.Layout.State, r[1], in.Slug+".json")
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		if changed.ModTime().After(info.ModTime()) {
			in.outOfDate = append(in.outOfDate, r[0])
		}
		if err := in.keep(path); err != nil {
			return err
		}
	}
	if in.Company == "" {
		return nil
	}
	return in.keep(finding.Path(in.Layout.Dir(workspace.DirFindings), in.Company))
}

func (in *inputs) keep(path string) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	in.raw = append(in.raw, data)
	return nil
}

// relative is path under root, else path itself.
func relative(root, path string) string {
	r, err := filepath.Rel(root, path)
	if err != nil || strings.HasPrefix(r, "..") {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(r)
}
