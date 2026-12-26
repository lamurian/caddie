package posting

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

const (
	closedURL = "https://jobs.example.org/7"
	closedDoc = `<html><head><title>Officer (P-3)</title></head><body><main><h1>Officer (P-3)</h1>` +
		`<p>This position is now closed.</p></main></body></html>`
)

// offline fails every request.
type offline struct{}

func (offline) Do(*http.Request) (*http.Response, error) { return nil, io.ErrUnexpectedEOF }

func TestSaveClosed(t *testing.T) {
	o := newOptions(t, false)
	o.Client = fakeDoer{closedURL: closedDoc}
	_, err := Save(context.Background(), closedURL, o)
	want := `jobs.example.org/7 says "this position is now closed"`
	if !errors.Is(err, ErrClosed) || !strings.Contains(err.Error(), want) {
		t.Fatalf("got %v", err)
	}
	if files, _ := filepath.Glob(filepath.Join(o.Layout.Dir(workspace.DirPostings), "*")); len(files) != 0 {
		t.Errorf("a refused posting was written: %v", files)
	}
	o.Force = true
	res, err := Save(context.Background(), closedURL, o)
	if err != nil || res.Availability != "closed" || res.Evidence != want {
		t.Fatalf("forced: %+v, %v", res, err)
	}
	p := read(t, res.Path)
	if p.Availability != "closed" || p.AvailabilityEvidence != want || p.CheckedAt != "2026-10-28" ||
		p.Grade != "P-3" || p.Contract != "" {
		t.Errorf("frontmatter = %+v", p)
	}
	again, err := Save(context.Background(), closedURL, o)
	if err != nil || again.Created || again.Availability != "closed" {
		t.Errorf("saved twice: %+v, %v", again, err)
	}
}

func read(t *testing.T, path string) workspace.Posting {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	p, _, err := workspace.ParsePosting(path, data)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// older is a posting written before availability existed, hand-edited.
const older = "---\nslug: old\ntitle: 'Old'   # mine\nurl: https://jobs.example.org/7\n" +
	"deadline: 2027-01-01\nstatus: tailored\n---\n\n## Description\n\navailability: not a field\n"

func TestCheck(t *testing.T) {
	o := newOptions(t, false)
	path := filepath.Join(o.Layout.Dir(workspace.DirPostings), "old.md")
	mustWrite(t, path, older)
	o.Client = offline{}
	if _, err := Check(context.Background(), "old", o); !errors.Is(err, source.ErrFetch) {
		t.Fatalf("offline: %v", err)
	}
	if got, _ := os.ReadFile(path); string(got) != older {
		t.Errorf("a failed check changed the file:\n%s", got)
	}
	o.Client = fakeDoer{}
	res, err := Check(context.Background(), "old", o)
	if err != nil || res.Availability != "closed" || res.Evidence != "HTTP 404 from jobs.example.org/7" {
		t.Fatalf("gone: %+v, %v", res, err)
	}
	want := strings.Replace(older, "status: tailored", "availability: closed\n"+
		"availability_evidence: HTTP 404 from jobs.example.org/7\nchecked_at: 2026-10-28\nstatus: tailored", 1)
	if got, _ := os.ReadFile(path); string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	o.Client, o.Today = fakeDoer{closedURL: "<html><title>Officer</title><p>Deadline: 1 March 2027</p>"}, "2026-11-01"
	res, err = Check(context.Background(), "old", o)
	p := read(t, path)
	if err != nil || res.Availability != "open" || p.Availability != "open" || p.CheckedAt != "2026-11-01" ||
		p.Deadline != "2027-01-01" || p.Status != workspace.StatusTailored {
		t.Errorf("reopened: %+v %+v, %v", res, p, err)
	}
}

// Without a link there is nothing to read; a passed deadline still closes.
func TestCheckWithoutURL(t *testing.T) {
	o := newOptions(t, false)
	o.Client = offline{}
	path := filepath.Join(o.Layout.Dir(workspace.DirPostings), "p.md")
	mustWrite(t, path, "---\nslug: p\ndeadline: 2026-10-01\nstatus: saved\n---\n")
	res, err := Check(context.Background(), "p", o)
	if err != nil || res.Availability != "closed" {
		t.Errorf("%+v, %v", res, err)
	}
	if _, err := Check(context.Background(), "nope", o); !errors.Is(err, ErrNoPosting) {
		t.Errorf("unknown slug: %v", err)
	}
	if got, _ := os.ReadFile(path); !bytes.Contains(got, []byte("availability: closed\n")) {
		t.Errorf("not written:\n%s", got)
	}
}
