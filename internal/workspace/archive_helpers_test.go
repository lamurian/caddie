package workspace

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

const (
	arSlug    = "senior-data-scientist-at-acme"
	arResume  = "Resume-Mira-Example-Acme.pdf"
	arLetter  = "Cover-Letter-Mira-Example-Acme.pdf"
	arToday   = "2026-10-28"
	arBodyEnd = "\n---\n\n## Manual steps\n\n- [x] Done  \n\tno final newline"
)

// archiveWS builds a workspace in a temp dir holding the Acme posting with
// the given status, every artefact, a briefing, two emails and the files of
// a posting whose slug extends this one. It returns the layout, the options
// and the posting body.
func archiveWS(t *testing.T, status Status) (Layout, ArchiveOptions, []byte) {
	t.Helper()
	root := t.TempDir()
	l := Layout{Root: root, State: filepath.Join(root, ".caddie")}
	for _, d := range []string{DirPostings, DirApplied, DirResumes, DirCoverLetters, DirBriefings, DirEmails} {
		mkdirT(t, filepath.Join(root, d))
	}
	data, err := os.ReadFile("../../testdata/postings/" + arSlug + ".md")
	if err != nil {
		t.Fatal(err)
	}
	p, body, err := ParsePosting("fixture", data)
	if err != nil {
		t.Fatal(err)
	}
	p.Status = status
	body = append(body, arBodyEnd...)
	writeT(t, filepath.Join(l.Dir(DirPostings), arSlug+".md"), string(append(p.Frontmatter(), body...)), 0o600)
	files := map[string]string{
		"resumes/" + arSlug + ".md":            "# resume",
		"resumes/" + arResume:                  "%PDF resume",
		"cover-letters/" + arSlug + ".md":      "# letter",
		"cover-letters/" + arLetter:            "%PDF letter",
		"briefings/" + arSlug + ".md":          "# briefing",
		"emails/" + arSlug + "-enquiry.md":     "enquiry",
		"emails/" + arSlug + "-follow-up.md":   "follow up",
		"emails/" + arSlug + "-2-follow-up.md": "another posting's",
		"briefings/" + arSlug + "-2.md":        "another posting's",
		"cover-letters/" + arSlug + "-2.md":    "another posting's",
	}
	for name, content := range files {
		writeT(t, filepath.Join(root, name), content, 0o644)
	}
	o := ArchiveOptions{Slug: arSlug, AppliedAt: arToday, FollowUpDays: 7,
		ResumePDF: arResume, LetterPDF: arLetter,
		Emails: []string{arSlug + "-enquiry.md", arSlug + "-follow-up.md"}}
	return l, o, body
}

func mkdirT(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
}

func writeT(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}

// tree maps every path under root to its content and mode ("dir" for
// directories), so two snapshots are equal only if the tree is identical.
func tree(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		r, _ := filepath.Rel(root, path)
		if d.IsDir() {
			out[r] = "dir"
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		out[r] = fi.Mode().String() + " " + string(data)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// sameTree reports the first difference between two snapshots.
func sameTree(t *testing.T, before, after map[string]string) {
	t.Helper()
	for k, v := range before {
		if got, ok := after[k]; !ok || got != v {
			t.Errorf("%s changed or missing: %q → %q", k, v, got)
		}
	}
	for k := range after {
		if _, ok := before[k]; !ok {
			t.Errorf("%s appeared", k)
		}
	}
}

// failOn makes the n-th call of the injectable rename fail and restores it
// when the test ends.
func failOn(t *testing.T, n ...int) {
	t.Helper()
	calls := 0
	fail := map[int]bool{}
	for _, i := range n {
		fail[i] = true
	}
	rename = func(from, to string) error {
		calls++
		if fail[calls] {
			return &os.LinkError{Op: "rename", Old: from, New: to, Err: fs.ErrPermission}
		}
		return os.Rename(from, to)
	}
	t.Cleanup(func() { rename = os.Rename })
}
