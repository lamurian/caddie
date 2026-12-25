package harness

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// shimmed is a workspace whose caddie is the given shell script.
func shimmed(t *testing.T, script string) string {
	t.Helper()
	ws := logged(t)
	write(t, filepath.Join(ws, privateDir, "caddie"), "#!/bin/sh\n"+script)
	write(t, filepath.Join(ws, "history", "about.md"), "true")
	if err := remember(ws); err != nil {
		t.Fatal(err)
	}
	return ws
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o700); err != nil {
		t.Fatal(err)
	}
}

func TestShimPassesThrough(t *testing.T) {
	ws := shimmed(t, `cat; echo " $1 $CADDIE_WORKSPACE ${CADDIE_ANSWERS:-unset}"; echo oops >&2
mkdir -p "$CADDIE_WORKSPACE/findings"; echo x > "$CADDIE_WORKSPACE/findings/a.md"; exit 7`)
	t.Setenv("CADDIE_ANSWERS", "/home/someone/answers.yml")
	var out, stderr bytes.Buffer
	code, err := Shim(ws, []string{"verify"}, Stdio{In: strings.NewReader("in"), Out: &out, Err: &stderr})
	if err != nil || code != 7 {
		t.Fatalf("code=%d err=%v", code, err)
	}
	want := "in verify " + ws + " unset\n"
	if out.String() != want || stderr.String() != "oops\n" {
		t.Errorf("out=%q err=%q", out.String(), stderr.String())
	}
	events, err := readEvents(ws)
	if err != nil || len(events) != 1 {
		t.Fatalf("events=%v err=%v", events, err)
	}
	// What caddie itself wrote is not a change by hand.
	if e := events[0]; e.Exit != 7 || e.Out != want || !slices.Equal(e.Args, []string{"verify"}) {
		t.Errorf("event %+v", e)
	}
}

func TestShimSeesChangesByHand(t *testing.T) {
	ws := shimmed(t, "exit 0")
	write(t, filepath.Join(ws, "history", "about.md"), "I have a PhD")
	write(t, filepath.Join(ws, ".caddie", "verified", "abc"), "{}")
	write(t, filepath.Join(ws, "resumes", "s.md"), "drafts are the agent's to write")
	for range 2 {
		if _, err := Shim(ws, []string{"validate"}, quiet); err != nil {
			t.Fatal(err)
		}
	}
	events, err := readEvents(ws)
	if err != nil || len(events) != 3 {
		t.Fatalf("events=%v err=%v", events, err)
	}
	want := []string{".caddie/verified/abc added", "history/about.md edited"}
	if events[0].Type != eventChanged || !slices.Equal(events[0].Files, want) {
		t.Errorf("changed %v, want %v", events[0].Files, want)
	}
}

func TestDrafts(t *testing.T) {
	ws := t.TempDir()
	write(t, filepath.Join(ws, "resumes", "README.md"), "not a draft")
	write(t, filepath.Join(ws, "resumes", "s.md"), "changed")
	write(t, filepath.Join(ws, "applied", "t", "cover-letter.md"), "changed too")
	write(t, filepath.Join(ws, "emails", "s-enquiry.md"), "hello")
	write(t, filepath.Join(ws, ".caddie", "verified", "old1"), `{"path":"resumes/s.md"}`)
	write(t, filepath.Join(ws, ".caddie", "verified", "old2"), `{"path":"cover-letters/t.md"}`)
	got, err := drafts(ws)
	want := []Draft{
		{Path: "resumes/s.md", Kind: "resume", State: draftEdited},
		{Path: "emails/s-enquiry.md", Kind: "email", State: draftUnverified},
		{Path: "applied/t/cover-letter.md", Kind: "cover-letter", State: draftEdited},
	}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("got %+v err=%v", got, err)
	}
}
