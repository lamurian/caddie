package workspace

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// Every refusal happens before anything moves: the tree is byte-identical.
func TestArchiveRefusals(t *testing.T) {
	cases := []struct {
		name   string
		status Status
		setup  func(t *testing.T, l Layout, o *ArchiveOptions)
		err    error
	}{
		{"dest posting exists", StatusRendered, func(t *testing.T, l Layout, _ *ArchiveOptions) {
			writeT(t, filepath.Join(l.Dir(DirApplied), arSlug+".md"), "old", 0o644)
		}, ErrDestExists},
		{"dest dir exists", StatusRendered, func(t *testing.T, l Layout, _ *ArchiveOptions) {
			mkdirT(t, filepath.Join(l.Dir(DirApplied), arSlug))
		}, ErrDestExists},
		{"already applied", StatusApplied, nil, ErrIllegalTransition},
		{"manual posting", StatusManual, nil, ErrIllegalTransition},
		{"not found", StatusRendered, func(_ *testing.T, _ Layout, o *ArchiveOptions) { o.Slug = "nope" }, os.ErrNotExist},
		{"email is a directory", StatusSaved, func(t *testing.T, l Layout, o *ArchiveOptions) {
			o.Emails = []string{arSlug + "-thank-you.md"}
			mkdirT(t, filepath.Join(l.Dir(DirEmails), o.Emails[0]))
		}, ErrBadArchive},
		{"bad date", StatusRendered, func(_ *testing.T, _ Layout, o *ArchiveOptions) { o.AppliedAt = "2026-13-01" }, ErrBadArchive},
		{"negative days", StatusRendered, func(_ *testing.T, _ Layout, o *ArchiveOptions) { o.FollowUpDays = -1 }, ErrBadArchive},
		{"slug escapes", StatusRendered, func(_ *testing.T, _ Layout, o *ArchiveOptions) { o.Slug = "../postings/x" }, ErrBadArchive},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l, o, _ := archiveWS(t, c.status)
			if c.setup != nil {
				c.setup(t, l, &o)
			}
			before := tree(t, l.Root)
			if _, err := Archive(l, o); !errors.Is(err, c.err) {
				t.Errorf("err %v, want %v", err, c.err)
			}
			sameTree(t, before, tree(t, l.Root))
		})
	}
}

// An injected failure at any step leaves everything where it started.
func TestArchiveRollback(t *testing.T) {
	cases := []struct {
		name   string
		inject func(t *testing.T, o *ArchiveOptions)
	}{
		{"first rename", func(t *testing.T, _ *ArchiveOptions) { failOn(t, 1) }},
		{"third rename", func(t *testing.T, _ *ArchiveOptions) { failOn(t, 3) }},
		{"last email rename", func(t *testing.T, _ *ArchiveOptions) { failOn(t, 7) }},
		{"posting write", func(t *testing.T, _ *ArchiveOptions) {
			writePosting = func(string, []byte, os.FileMode) error { return fs.ErrPermission }
			t.Cleanup(func() { writePosting = writeNew })
		}},
		{"source remove", func(t *testing.T, _ *ArchiveOptions) {
			removeFile = func(string) error { return fs.ErrPermission }
			t.Cleanup(func() { removeFile = os.Remove })
		}},
		{"commit", func(_ *testing.T, o *ArchiveOptions) { o.Commit = func() error { return fs.ErrPermission } }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l, o, _ := archiveWS(t, StatusRendered)
			before := tree(t, l.Root)
			c.inject(t, &o)
			_, err := Archive(l, o)
			if !errors.Is(err, fs.ErrPermission) || strings.Contains(err.Error(), "could not undo") {
				t.Errorf("err %v", err)
			}
			sameTree(t, before, tree(t, l.Root))
		})
	}
}

// When an undo also fails the error names the step left behind.
func TestArchiveUndoFailureNamed(t *testing.T) {
	l, o, _ := archiveWS(t, StatusRendered)
	failOn(t, 3, 5) // 3: the resume PDF fails; 4, 5: undo cover-letter.md, resume.md (fails)
	_, err := Archive(l, o)
	if !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("err %v", err)
	}
	msg := err.Error()
	if !strings.Contains(msg, "could not undo") || !strings.Contains(msg, "resume.md") ||
		!strings.Contains(msg, filepath.Join(l.Dir(DirApplied), arSlug)) {
		t.Errorf("error does not name the stuck steps: %s", msg)
	}
	if _, serr := os.Stat(filepath.Join(l.Dir(DirPostings), arSlug+".md")); serr != nil {
		t.Errorf("source posting gone: %v", serr)
	}
}

// Across devices a rename falls back to copy and remove, with rollback too.
func TestArchiveCrossDevice(t *testing.T) {
	exdev := func(t *testing.T) {
		rename = func(from, to string) error {
			return &os.LinkError{Op: "rename", Old: from, New: to, Err: syscall.EXDEV}
		}
		t.Cleanup(func() { rename = os.Rename })
	}
	l, o, _ := archiveWS(t, StatusRendered)
	exdev(t)
	res, err := Archive(l, o)
	if err != nil || len(res.Moved) != 7 {
		t.Fatalf("got %+v, %v", res, err)
	}
	got := tree(t, l.Root)
	if got[filepath.Join("applied", arSlug, arResume)] != "-rw-r--r-- %PDF resume" {
		t.Errorf("copied pdf: %q", got[filepath.Join("applied", arSlug, arResume)])
	}
	if _, ok := got[filepath.Join("resumes", arResume)]; ok {
		t.Error("source pdf left behind after copy")
	}

	l, o, _ = archiveWS(t, StatusRendered)
	before := tree(t, l.Root)
	o.Commit = func() error { return fs.ErrPermission }
	if _, err := Archive(l, o); !errors.Is(err, fs.ErrPermission) {
		t.Errorf("err %v", err)
	}
	sameTree(t, before, tree(t, l.Root))
}
