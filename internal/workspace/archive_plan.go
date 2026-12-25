package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// briefingsDir holds briefings/<slug>.md (PRD §6.2).
const briefingsDir = "briefings"

// fileMove is one artefact to relocate.
type fileMove struct{ from, to string }

// movePlan lists the artefacts that exist (moves) and the ones that do not
// (skipped, workspace-relative source paths). dir is applied/<slug>/.
type movePlan struct {
	dir     string
	moves   []fileMove
	skipped []string
}

// planArtefacts finds the drafts, PDFs, briefing and emails to move into
// dir. Nothing is touched. Only regular files count. Emails keep their
// names under dir/emails/, so `caddie verify` still knows them.
func planArtefacts(l Layout, o ArchiveOptions, dir string) (movePlan, error) {
	plan := movePlan{dir: dir, skipped: []string{}}
	resumes, letters := l.Dir(DirResumes), l.Dir(DirCoverLetters)
	cands := []fileMove{
		{filepath.Join(resumes, o.Slug+".md"), filepath.Join(dir, "resume.md")},
		{filepath.Join(letters, o.Slug+".md"), filepath.Join(dir, "cover-letter.md")},
	}
	if o.ResumePDF != "" {
		cands = append(cands, fileMove{filepath.Join(resumes, o.ResumePDF), filepath.Join(dir, o.ResumePDF)})
	}
	if o.LetterPDF != "" {
		cands = append(cands, fileMove{filepath.Join(letters, o.LetterPDF), filepath.Join(dir, o.LetterPDF)})
	}
	cands = append(cands, fileMove{filepath.Join(l.Dir(briefingsDir), o.Slug+".md"), filepath.Join(dir, "briefing.md")})
	for _, name := range o.Emails {
		cands = append(cands, fileMove{filepath.Join(l.Dir(DirEmails), name), filepath.Join(dir, DirEmails, name)})
	}
	for _, c := range cands {
		ok, err := isRegular(c.from)
		if err != nil {
			return movePlan{}, err
		}
		if ok {
			plan.moves = append(plan.moves, c)
		} else {
			plan.skipped = append(plan.skipped, rel(l.Root, c.from))
		}
	}
	return plan, nil
}

// isRegular reports whether path is a regular file; absent is false, nil.
func isRegular(path string) (bool, error) {
	fi, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !fi.Mode().IsRegular() {
		return false, fmt.Errorf("%w: %s is not a regular file", ErrBadArchive, path)
	}
	return true, nil
}
