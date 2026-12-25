package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Sentinel errors for Archive (ADR 0026).
var (
	ErrDestExists = errors.New("destination already exists")
	ErrBadArchive = errors.New("invalid archive options")
)

// ArchiveOptions says which posting goes to applied/ and how.
type ArchiveOptions struct {
	Slug         string
	AppliedAt    string // YYYY-MM-DD
	FollowUpDays int    // apply.follow_up_days; ≥ 0
	ResumePDF    string // base name of the resume PDF (document.PDFName); "" = none
	LetterPDF    string // base name of the cover-letter PDF; "" = none
	// Emails are the base names in emails/ that belong to this posting.
	// The caller picks them: which names those are is document's rule.
	Emails []string
	// Commit, when set, runs after everything has moved; its error undoes
	// the whole archive.
	Commit func() error
}

// ArchiveResult says what moved. Paths are workspace-relative and
// slash-separated (absolute when outside the workspace).
type ArchiveResult struct {
	Posting       string
	Moved         []string
	Skipped       []string
	FollowUpAfter string
}

// Archive relocates postings/<slug>.md to applied/<slug>.md and its
// documents into applied/<slug>/ (ADR 0026), updating the frontmatter.
// Every check runs before anything moves; a failure while moving, or in
// Commit, is rolled back. Errors wrap ErrBadArchive, ErrIllegalTransition,
// ErrDestExists, ErrBadPosting or os.ErrNotExist, or are Commit's.
func Archive(l Layout, o ArchiveOptions) (ArchiveResult, error) {
	day, err := checkOptions(o)
	if err != nil {
		return ArchiveResult{}, err
	}
	src := filepath.Join(l.Dir(DirPostings), o.Slug+".md")
	p, body, post, err := readSource(src)
	if err != nil {
		return ArchiveResult{}, err
	}
	dest := l.Dir(DirApplied)
	if err := checkDest(dest, o.Slug); err != nil {
		return ArchiveResult{}, err
	}
	p.Status, p.AppliedAt = StatusApplied, o.AppliedAt
	p.FollowUpAfter = day.AddDate(0, 0, o.FollowUpDays).Format(time.DateOnly)
	plan, err := planArtefacts(l, o, filepath.Join(dest, o.Slug))
	if err != nil {
		return ArchiveResult{}, err
	}
	post.dst = filepath.Join(dest, o.Slug+".md")
	post.new = append(p.Frontmatter(), body...)
	if err := execute(plan, post, o.Commit); err != nil {
		return ArchiveResult{}, err
	}
	res := ArchiveResult{Posting: rel(l.Root, post.dst), Moved: []string{},
		Skipped: plan.skipped, FollowUpAfter: p.FollowUpAfter}
	for _, m := range plan.moves {
		res.Moved = append(res.Moved, rel(l.Root, m.to))
	}
	return res, nil
}

// checkOptions validates the slug, date and days and returns the date.
func checkOptions(o ArchiveOptions) (time.Time, error) {
	if o.Slug == "" || o.Slug != filepath.Base(o.Slug) || o.Slug == "." || o.Slug == ".." ||
		strings.ContainsAny(o.Slug, `/\`) {
		return time.Time{}, fmt.Errorf("%w: bad slug %q", ErrBadArchive, o.Slug)
	}
	day, err := time.Parse(time.DateOnly, o.AppliedAt)
	if err != nil {
		return day, fmt.Errorf("%w: applied date %q is not YYYY-MM-DD", ErrBadArchive, o.AppliedAt)
	}
	if o.FollowUpDays < 0 {
		return day, fmt.Errorf("%w: follow_up_days %d is negative", ErrBadArchive, o.FollowUpDays)
	}
	return day, nil
}

// readSource reads and parses the posting and checks that it may become
// applied. The postingMove holds the file as it is, for the rollback.
func readSource(src string) (Posting, []byte, postingMove, error) {
	data, err := os.ReadFile(src)
	if err != nil {
		return Posting{}, nil, postingMove{}, err
	}
	fi, err := os.Stat(src)
	if err != nil {
		return Posting{}, nil, postingMove{}, err
	}
	p, body, err := ParsePosting(src, data)
	if err != nil {
		return Posting{}, nil, postingMove{}, err
	}
	if err := Transition(p.Status, StatusApplied); err != nil {
		return Posting{}, nil, postingMove{}, fmt.Errorf("%s: %w", src, err)
	}
	return p, body, postingMove{src: src, old: data, mode: fi.Mode().Perm()}, nil
}

// checkDest refuses when <dest>/<slug>.md or <dest>/<slug>/ exists.
func checkDest(dest, slug string) error {
	for _, p := range []string{filepath.Join(dest, slug+".md"), filepath.Join(dest, slug)} {
		_, err := os.Lstat(p)
		if err == nil {
			return fmt.Errorf("%w: %s", ErrDestExists, p)
		}
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

// rel returns path relative to root, slash-separated; absolute and
// slash-separated when it lies outside root.
func rel(root, path string) string {
	r, err := filepath.Rel(root, path)
	if err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(r)
}
