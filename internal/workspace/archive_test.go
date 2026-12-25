package workspace

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestArchive(t *testing.T) {
	for _, status := range []Status{StatusSaved, StatusTailored, StatusRendered} {
		t.Run(string(status), func(t *testing.T) {
			l, o, wantBody := archiveWS(t, status)
			res, err := Archive(l, o)
			if err != nil {
				t.Fatal(err)
			}
			checkResult(t, res)
			p := checkArchived(t, l, res.Posting, wantBody)
			if p.Status != StatusApplied || p.AppliedAt != arToday || p.FollowUpAfter != "2026-11-04" {
				t.Errorf("frontmatter %+v", p)
			}
			checkSources(t, l, res)
		})
	}
}

func checkResult(t *testing.T, res ArchiveResult) {
	t.Helper()
	dir := "applied/" + arSlug + "/"
	want := ArchiveResult{
		Posting: "applied/" + arSlug + ".md",
		Moved: []string{dir + "resume.md", dir + "cover-letter.md", dir + arResume, dir + arLetter,
			dir + "briefing.md", dir + "emails/" + arSlug + "-enquiry.md",
			dir + "emails/" + arSlug + "-follow-up.md"},
		Skipped: []string{}, FollowUpAfter: "2026-11-04",
	}
	if !reflect.DeepEqual(res, want) {
		t.Errorf("result\n%+v\nwant\n%+v", res, want)
	}
}

// checkSources asserts that the moved files are gone from their source and
// that nothing of another posting went with them.
func checkSources(t *testing.T, l Layout, res ArchiveResult) {
	t.Helper()
	got := tree(t, l.Root)
	for _, f := range res.Moved {
		if _, ok := got[filepath.FromSlash(f)]; !ok {
			t.Errorf("%s not moved", f)
		}
	}
	for _, gone := range []string{"postings/" + arSlug + ".md", "resumes/" + arSlug + ".md",
		"resumes/" + arResume, "cover-letters/" + arSlug + ".md", "cover-letters/" + arLetter,
		"briefings/" + arSlug + ".md", "emails/" + arSlug + "-enquiry.md",
		"emails/" + arSlug + "-follow-up.md"} {
		if _, ok := got[filepath.FromSlash(gone)]; ok {
			t.Errorf("%s still present", gone)
		}
	}
	for _, kept := range []string{"emails", "emails/" + arSlug + "-2-follow-up.md",
		"briefings/" + arSlug + "-2.md", "cover-letters/" + arSlug + "-2.md"} {
		if _, ok := got[filepath.FromSlash(kept)]; !ok {
			t.Errorf("%s removed", kept)
		}
	}
}

// checkArchived parses the archived posting, checks its body is the
// original byte for byte, its mode 0600 and no temp file is left.
func checkArchived(t *testing.T, l Layout, posting string, wantBody []byte) Posting {
	t.Helper()
	path := filepath.Join(l.Root, filepath.FromSlash(posting))
	data, fi := snapshot(t, path)
	p, body, err := ParsePosting(path, data)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(body, wantBody) {
		t.Errorf("body changed:\n%q\nwant\n%q", body, wantBody)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("mode %v, want 0600", fi.Mode().Perm())
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), ".*tmp*")); len(left) > 0 {
		t.Errorf("temp files left: %v", left)
	}
	return p
}

func TestArchiveFollowUpMath(t *testing.T) {
	cases := []struct {
		day  string
		days int
		want string
	}{
		{"2026-01-30", 3, "2026-02-02"},
		{"2026-12-29", 7, "2027-01-05"},
		{"2028-02-27", 2, "2028-02-29"},
		{"2026-11-03", 0, "2026-11-03"},
	}
	for _, c := range cases {
		l, o, _ := archiveWS(t, StatusRendered)
		o.AppliedAt, o.FollowUpDays = c.day, c.days
		res, err := Archive(l, o)
		if err != nil || res.FollowUpAfter != c.want {
			t.Errorf("%s + %d: %+v (%v), want %s", c.day, c.days, res, err, c.want)
		}
	}
}

// Every optional artefact may be absent, briefings/ and emails/ included.
func TestArchivePostingOnly(t *testing.T) {
	l, o, wantBody := archiveWS(t, StatusSaved)
	for _, d := range []string{DirResumes, DirCoverLetters, briefingsDir, DirEmails} {
		if err := os.RemoveAll(l.Dir(d)); err != nil {
			t.Fatal(err)
		}
	}
	o.ResumePDF, o.LetterPDF, o.Emails = "", "", nil
	res, err := Archive(l, o)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"resumes/" + arSlug + ".md", "cover-letters/" + arSlug + ".md",
		"briefings/" + arSlug + ".md"}
	if len(res.Moved) != 0 || !reflect.DeepEqual(res.Skipped, want) {
		t.Errorf("moved %v skipped %v", res.Moved, res.Skipped)
	}
	checkArchived(t, l, res.Posting, wantBody)
}
