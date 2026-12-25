package posting

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/source"
)

func add(t *testing.T, o Options, slug string, in PageInput) AddedPage {
	t.Helper()
	res, err := AddPage(context.Background(), slug, in, o)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestAddPage(t *testing.T) {
	o := linkedOptions(t, fakeDoer{
		"https://jobs.example.org/pay":  "<p>The annual salary is EUR 60,000 for this post.</p>",
		"https://jobs.example.org/scan": "<p>Scan.</p>",
	})
	slug := save(t, o, Text{Text: "Title: Analyst\nCompany: Initech\nWe analyse data."}).Slug
	path := o.Layout.Root + "/postings/" + slug + ".md"
	appendFile(t, path, "\n## Manual steps\n\n- [ ] Post the form\n")

	const tor = "https://jobs.example.org/tor"
	got := add(t, o, slug, PageInput{URL: tor, Pasted: true, Text: "We analyse data.\nYou write reports each month."})
	if !got.Changed || got.Page.Status != Pasted || got.Page.Characters != len("You write reports each month.") {
		t.Errorf("pasted = %+v", got)
	}
	got = add(t, o, slug, PageInput{URL: "https://jobs.example.org/pay"})
	if !got.SalaryFilled || got.Page.Status != Fetched {
		t.Errorf("fetched = %+v", got)
	}
	before, _ := os.ReadFile(path)
	if again := add(t, o, slug, PageInput{URL: "https://jobs.example.org/pay"}); again.SalaryFilled {
		t.Errorf("again = %+v", again)
	}
	got = add(t, o, slug, PageInput{URL: "https://jobs.example.org/scan"})
	if got.Page.Status != NotRead || !strings.Contains(got.Page.Reason, "no readable text") {
		t.Errorf("scan = %+v", got)
	}
	p, body := readPosting(t, path)
	if p.SalaryMin != 60000 || strings.Count(string(before), "### ") != 2 {
		t.Errorf("salary %+v\n%s", p, before)
	}
	want(t, body, "## Linked pages", "### "+tor+"\n\n- status: pasted 2026-10-28", "> You write reports each month.",
		"- status: not read 2026-10-28: no readable text", "## Manual steps\n\n- [ ] Post the form\n")
	if strings.Index(body, "## Linked pages") > strings.Index(body, "## Manual steps") {
		t.Errorf("order:\n%s", body)
	}
}

func appendFile(t *testing.T, path, text string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, text...), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Pasted text without a URL gets its own entry, once; a failed read never
// replaces what was read before.
func TestAddPageEntries(t *testing.T) {
	o := linkedOptions(t, fakeDoer{"https://jobs.example.org/p": "<p>Scan.</p>"})
	slug := save(t, o, Text{Text: "Title: Analyst\nCompany: Initech\nWe analyse data."}).Slug
	one := PageInput{Pasted: true, Text: "Annex one\nLists the duty stations."}
	add(t, o, slug, one)
	if again := add(t, o, slug, one); again.Changed {
		t.Errorf("same text changed the posting: %+v", again)
	}
	add(t, o, slug, PageInput{Pasted: true, Text: "Annex two\nLists the grades."})
	add(t, o, slug, PageInput{URL: "https://jobs.example.org/p", Pasted: true, Text: "The full description is here."})
	if kept := add(t, o, slug, PageInput{URL: "https://jobs.example.org/p"}); kept.Changed {
		t.Errorf("a failed read replaced a good one: %+v", kept)
	}
	_, body := readPosting(t, o.Layout.Root+"/postings/"+slug+".md")
	want(t, body, "### Pasted text\n", "> Annex one", "### Pasted text 2\n", "> Annex two", "> The full description is here.")
	if strings.Count(body, "### ") != 3 {
		t.Errorf("entries:\n%s", body)
	}
}

func TestAddPageErrors(t *testing.T) {
	o := linkedOptions(t, fakeDoer{})
	slug := save(t, o, Text{Text: "Title: Analyst\nCompany: Initech\nWe analyse data."}).Slug
	for url, want := range map[string]error{
		"https://jobs.example.org/gone": source.ErrFetch, "http://127.0.0.1/x": source.ErrRefused,
		"https://blocked.example/x": source.ErrNoFetch,
	} {
		if _, err := AddPage(context.Background(), slug, PageInput{URL: url}, o); !errors.Is(err, want) {
			t.Errorf("%s: %v, want %v", url, err, want)
		}
	}
	if _, err := AddPage(context.Background(), "nope", PageInput{Pasted: true, Text: "x"}, o); !errors.Is(err, ErrNoPosting) {
		t.Errorf("unknown slug: %v", err)
	}
	if _, err := AddPage(context.Background(), slug, PageInput{Pasted: true}, o); !errors.Is(err, ErrInput) {
		t.Errorf("empty text: %v", err)
	}
	if _, body := readPosting(t, o.Layout.Root+"/postings/"+slug+".md"); strings.Contains(body, "## Linked pages") {
		t.Errorf("a failure changed the posting:\n%s", body)
	}
}

// `posting check` never requests a no-fetch site.
func TestCheckNoFetch(t *testing.T) {
	o := linkedOptions(t, fakeDoer{})
	in := Text{Text: "Title: Analyst\nCompany: Blocked\nWe analyse data.", URL: "https://www.blocked.example/jobs/9"}
	res := save(t, o, in)
	if _, err := Check(context.Background(), res.Slug, o); !errors.Is(err, source.ErrNoFetch) {
		t.Errorf("got %v", err)
	}
}
