package posting

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

const jobURL = "https://jobs.example.org/7"

const jobPage = `<html><head><title>Data Analyst</title><meta property="og:site_name" content="Initech"></head><body>
<nav><a href="/salary">Salaries</a></nav><main><h1>Data Analyst</h1><p>We analyse data.</p>
<p><a href="/tor">Terms of reference</a> <a href="/pay">Pay and benefits</a>
<a href="/annex.pdf">Annex</a> <a href="http://10.0.0.1/salary">Internal salary list</a>
<a href="https://www.blocked.example/benefits">Benefits</a></p></main></body></html>`

var linkedRoutes = fakeDoer{
	jobURL: jobPage,
	"https://jobs.example.org/tor": `<main><h1>Terms of reference</h1><p>We analyse data.</p>
<p>The analyst writes a monthly report on admissions.</p><p>## Duties</p><p>- [ ] a box</p></main>`,
	"https://jobs.example.org/pay":       `<main><p>The annual salary is EUR 60,000 - 70,000 for this post.</p></main>`,
	"https://jobs.example.org/annex.pdf": `<p>Annex.</p>`, // too little text
}

const noFetchPortal = "example-nofetch"

func linkedOptions(t *testing.T, routes fakeDoer) Options {
	t.Helper()
	o := newOptions(t, false)
	o.Client = routes
	o.Portals = []source.Portal{{Org: noFetchPortal, Name: "Blocked", ListingURL: "https://www.blocked.example/jobs",
		NoFetch: true, SkipReason: "terms"}}
	return o
}

func readPosting(t *testing.T, path string) (workspace.Posting, string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	p, body, err := workspace.ParsePosting(path, data)
	if err != nil {
		t.Fatal(err)
	}
	return p, string(body)
}

func want(t *testing.T, body string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(body, part) {
			t.Errorf("lacks %q:\n%s", part, body)
		}
	}
}

// Linked pages are read one hop, each recorded with what it added or why it
// could not be read, and a single stated salary fills an empty one.
func TestSaveFollowsLinks(t *testing.T) {
	o := linkedOptions(t, linkedRoutes)
	res, err := Save(context.Background(), jobURL, o)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Linked) != 5 {
		t.Fatalf("linked = %+v", res.Linked)
	}
	p, body := readPosting(t, res.Path)
	if p.SalaryMin != 60000 || p.SalaryMax != 70000 || p.SalaryCurrency != "EUR" || p.SalaryPeriod != "year" {
		t.Errorf("salary = %+v", p)
	}
	want(t, body, "## Linked pages\n\n_Copied from other pages",
		"### https://jobs.example.org/tor\n\n- link: \"Terms of reference\"\n- status: fetched 2026-10-28\n",
		"> The analyst writes a monthly report on admissions.", "> ## Duties\n> - [ ] a box",
		"salary 60000-70000 EUR per year, set as the posting's salary from this page",
		"- status: not read 2026-10-28: refused: a private, loopback or local address",
		"- status: not read 2026-10-28: the site's terms forbid automated collection",
		"- status: not read 2026-10-28: no readable text")
	if strings.Count(body, "We analyse data.") != 1 || strings.Contains(body, "jobs.example.org/salary") {
		t.Errorf("repeated text or a navigation link:\n%s", body)
	}
}

func TestLinkedFailures(t *testing.T) {
	o := linkedOptions(t, fakeDoer{jobURL: jobPage, "https://jobs.example.org/pay": "<p>Salary: EUR 50,000 per year. Salary: EUR 90,000 per year.</p>"})
	res, err := Save(context.Background(), jobURL, o)
	if err != nil {
		t.Fatal(err)
	}
	p, body := readPosting(t, res.Path)
	if p.SalaryMin != 0 {
		t.Errorf("a salary was chosen among several: %+v", p)
	}
	want(t, body, "not read 2026-10-28: HTTP 404", "several figures on this page, none taken")
}

// A linked PDF is read through pdftotext, else listed as not read.
func TestLinkedPDF(t *testing.T) {
	routes := fakeDoer{jobURL: jobPage, "https://jobs.example.org/annex.pdf": "%PDF-1.4 fictional"}
	o := linkedOptions(t, routes)
	res, err := Save(context.Background(), jobURL, o)
	if err != nil {
		t.Fatal(err)
	}
	_, body := readPosting(t, res.Path)
	want(t, body, "a PDF, and pdftotext (poppler-utils) is not installed")

	o = linkedOptions(t, routes)
	o.PDF = func(context.Context, []byte) (string, error) {
		return "Annex one lists the duty stations in full.", nil
	}
	if res, err = Save(context.Background(), jobURL, o); err != nil {
		t.Fatal(err)
	}
	_, body = readPosting(t, res.Path)
	want(t, body, "> Annex one lists the duty stations in full.")

	o = linkedOptions(t, routes)
	o.PDF = func(context.Context, []byte) (string, error) { return "", errors.New("broken") }
	if res, err = Save(context.Background(), jobURL, o); err != nil {
		t.Fatal(err)
	}
	_, body = readPosting(t, res.Path)
	want(t, body, "pdftotext could not read the PDF")
}

// A directly given URL on a no-fetch site or a private address is refused
// without a request.
func TestSaveRefused(t *testing.T) {
	o := linkedOptions(t, fakeDoer{})
	_, err := Save(context.Background(), "https://www.blocked.example/jobs/1", o)
	if !errors.Is(err, source.ErrNoFetch) || !strings.Contains(err.Error(), "posting save --text") {
		t.Errorf("no-fetch: %v", err)
	}
	if _, err := Save(context.Background(), "http://192.168.1.4/job", o); !errors.Is(err, source.ErrRefused) {
		t.Errorf("private: %v", err)
	}
}
