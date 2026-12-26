package outcome

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/lamurian/caddie/internal/document"
	"github.com/lamurian/caddie/internal/fit"
	"github.com/lamurian/caddie/internal/memory"
	"github.com/lamurian/caddie/internal/workspace"
)

// Sentinel errors of Add; each message says what to do.
var (
	ErrInvalid  = errors.New("invalid outcome")
	ErrState    = errors.New("outcome not possible")
	ErrNotFound = errors.New("no such posting")
)

// record writes one line to the log; a test swaps it to make it fail.
var record = appendEntry

// Request is one `caddie outcome add`.
type Request struct {
	Slug  string
	Stage Stage
	On    string // YYYY-MM-DD; "" = Today
	Note  string // one line
	Today string // YYYY-MM-DD
	// Only `applied` uses these.
	FollowUpDays int
	ResumePDF    string // base name (document.PDFName); "" = none
	LetterPDF    string
}

// Result is what `caddie outcome add` prints: the logged line and, when the
// posting was archived, what moved.
type Result struct {
	Entry
	Posting       string           `json:"posting"`
	Moved         []string         `json:"moved"`
	Skipped       []string         `json:"skipped"`
	FollowUpAfter string           `json:"follow_up_after"`
	Problems      []memory.Problem `json:"problems"`
}

// Add logs an outcome. `applied` on a posting in postings/ archives it with
// its documents, all or nothing: if the line cannot be written, nothing
// moves. Errors wrap ErrInvalid, ErrState, ErrNotFound, fit.ErrMalformed or
// those of workspace.Archive.
func Add(l workspace.Layout, r Request) (Result, error) {
	e, err := r.entry()
	if err != nil {
		return Result{}, err
	}
	log, err := ReadLog(l.State)
	if err != nil {
		return Result{}, err
	}
	at, err := locate(l, r.Slug)
	if err != nil {
		return Result{}, err
	}
	res := Result{Entry: e, Posting: at.dir + "/" + r.Slug + ".md", Moved: []string{},
		Skipped: []string{}, FollowUpAfter: at.posting.FollowUpAfter, Problems: log.Problems}
	if err := allowed(r, at, log.For(r.Slug)); err != nil {
		return Result{}, err
	}
	if r.Stage != Applied {
		return res, record(l.State, res.Entry)
	}
	if res.NextRound, res.Acceptance, err = bands(l.State, r.Slug); err != nil {
		return Result{}, err
	}
	if at.dir != workspace.DirPostings {
		return res, record(l.State, res.Entry)
	}
	return archive(l, r, res)
}

// entry validates the stage, date and note and builds the log line.
func (r Request) entry() (Entry, error) {
	if !r.Stage.valid() {
		return Entry{}, fmt.Errorf("%w: unknown stage %q, want one of %v", ErrInvalid, r.Stage, Stages)
	}
	on := r.On
	if on == "" {
		on = r.Today
	}
	if _, err := time.Parse(time.DateOnly, on); err != nil {
		return Entry{}, fmt.Errorf("%w: date %q is not YYYY-MM-DD", ErrInvalid, on)
	}
	if on > r.Today {
		return Entry{}, fmt.Errorf("%w: date %s is in the future (today is %s)", ErrInvalid, on, r.Today)
	}
	note := strings.TrimSpace(r.Note)
	if strings.ContainsAny(note, "\r\n") {
		return Entry{}, fmt.Errorf("%w: the note must be one line", ErrInvalid)
	}
	return Entry{Slug: r.Slug, Stage: r.Stage, At: on, Note: note}, nil
}

// place is where a posting file lies and what its frontmatter says.
type place struct {
	dir     string
	posting workspace.Posting
}

// locate finds <slug>.md in applied/, the v2 manual/ or postings/.
func locate(l workspace.Layout, slug string) (place, error) {
	for _, dir := range []string{workspace.DirApplied, workspace.DirManual, workspace.DirPostings} {
		path := filepath.Join(l.Dir(dir), slug+".md")
		data, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return place{}, err
		}
		p, _, err := workspace.ParsePosting(path, data)
		return place{dir: dir, posting: p}, err
	}
	return place{}, fmt.Errorf("%w %q in postings/, applied/ or manual/", ErrNotFound, slug)
}

// allowed applies the order rules: nothing after a final stage, `applied`
// once, and every other stage only for an application.
func allowed(r Request, at place, history []Entry) error {
	// A v2 archive has applied_at and no `applied` line.
	applied := at.dir != workspace.DirPostings && at.posting.AppliedAt != ""
	for _, e := range history {
		if e.Stage.final() {
			return fmt.Errorf("%w: %s already ended with %s on %s", ErrState, r.Slug, e.Stage, e.At)
		}
		applied = applied || e.Stage == Applied
	}
	switch {
	case r.Stage == Applied && applied:
		return fmt.Errorf("%w: %s is already recorded as applied", ErrState, r.Slug)
	case r.Stage == Applied:
		return nil
	case !applied || at.dir == workspace.DirPostings:
		return fmt.Errorf("%w: log `caddie outcome add %s applied` before %s", ErrState, r.Slug, r.Stage)
	}
	return nil
}

// bands are those `caddie fit` saved for the posting; none is not an error.
func bands(stateDir, slug string) (nextRound, acceptance string, err error) {
	f, err := fit.Load(stateDir, slug)
	if errors.Is(err, fit.ErrNotFound) {
		return "", "", nil
	}
	return string(f.NextRound), string(f.Acceptance), err
}

// archive moves the posting to applied/ and writes the line as the last,
// undoable step.
func archive(l workspace.Layout, r Request, res Result) (Result, error) {
	emails, err := emailsOf(l, r.Slug)
	if err != nil {
		return Result{}, err
	}
	a, err := workspace.Archive(l, workspace.ArchiveOptions{
		Slug: r.Slug, AppliedAt: res.At, FollowUpDays: r.FollowUpDays,
		ResumePDF: r.ResumePDF, LetterPDF: r.LetterPDF, Emails: emails,
		Commit: func() error { return record(l.State, res.Entry) },
	})
	if err != nil {
		return Result{}, err
	}
	res.Posting, res.Moved, res.Skipped, res.FollowUpAfter = a.Posting, a.Moved, a.Skipped, a.FollowUpAfter
	return res, nil
}

// emailsOf names the files in emails/ that are emails of slug. The whole
// slug must match, so those of <slug>-2 stay where they are.
func emailsOf(l workspace.Layout, slug string) ([]string, error) {
	entries, err := os.ReadDir(l.Dir(workspace.DirEmails))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if s, _, err := document.ParseEmailName(e.Name()); err == nil && s == slug {
			out = append(out, e.Name())
		}
	}
	return out, nil
}
