package finding

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

const (
	budgetURL = "https://fho.example.org/budget"
	quote     = "the programme budget rises by 5 per cent"
	budget    = `<html><head><title>Budget</title></head><body>
<p>The Assembly of the Fictional Health Organization said:
<em>&ldquo;the programme&nbsp;budget rises
by 5 per cent&rdquo;</em> &mdash; a first.</p>
<script>var hidden = "staff will be cut by half next year";</script></body></html>`
)

var day = time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)

type page struct {
	status int
	body   string
}

// web is a fake Doer: URL to page; "" URLs fail, unknown ones are 404.
type web map[string]page

func (w web) Do(req *http.Request) (*http.Response, error) {
	p, ok := w[req.URL.String()]
	if !ok {
		p = page{status: http.StatusNotFound}
	}
	if p.status == 0 {
		return nil, errors.New("connection refused")
	}
	return &http.Response{StatusCode: p.status, Header: http.Header{},
		Body: io.NopCloser(strings.NewReader(p.body))}, nil
}

func entry() Entry {
	return Entry{Company: "Fictional Health Organization", Kind: "funding",
		Fact: "The programme budget grows by 5%.", Source: budgetURL, Quote: quote, Dated: "2026-11-30"}
}

func store(t *testing.T, w web) Store {
	t.Helper()
	return Store{Dir: t.TempDir(), Client: w, Today: day}
}

func load(t *testing.T, s Store, today time.Time) File {
	t.Helper()
	f, err := Load(Path(s.Dir, "Fictional Health Organization"), today)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestAddQuoteOnPage(t *testing.T) {
	s := store(t, web{budgetURL: {200, budget}})
	got, err := s.Add(context.Background(), entry())
	if err != nil {
		t.Fatal(err)
	}
	if got.Finding.Status != Checked || got.Note != "" || got.Refreshed {
		t.Errorf("added: %+v", got)
	}
	data, err := os.ReadFile(Path(s.Dir, "fictional-health-organization"))
	if err != nil {
		t.Fatal(err)
	}
	want := `---
company: Fictional Health Organization
updated: 2026-12-25
---
## Funding
- The programme budget grows by 5%.
  - source: https://fho.example.org/budget
  - quote: "the programme budget rises by 5 per cent"
  - dated: 2026-11-30 · checked: 2026-12-25 · status: checked
## Stability
## News
## Structure
## Hiring
`
	if string(data) != want {
		t.Errorf("file:\n%s\nwant:\n%s", data, want)
	}
	f := load(t, s, day)
	if len(f.Items[Funding]) != 1 || f.Items[Funding][0] != got.Finding || len(f.Missing()) != 4 {
		t.Errorf("loaded: %+v", f)
	}
}

func TestAddRefusedQuoteWritesNothing(t *testing.T) {
	for _, q := range []string{"the programme budget falls by 5 per cent", "staff will be cut by half next year"} {
		s := store(t, web{budgetURL: {200, budget}})
		e := entry()
		e.Quote = q
		if _, err := s.Add(context.Background(), e); !errors.Is(err, ErrQuoteAbsent) {
			t.Errorf("%q: got %v, want ErrQuoteAbsent", q, err)
		}
		if names, _ := os.ReadDir(s.Dir); len(names) != 0 {
			t.Errorf("%q: wrote %v", q, names)
		}
	}
}

func TestAddUnreadablePageIsUnchecked(t *testing.T) {
	cases := map[string]struct {
		page page
		note string
	}{
		"not found": {page{404, ""}, "HTTP 404"},
		"network":   {page{}, "the request failed"},
		"pdf":       {page{200, "%PDF-1.7 the programme budget"}, "not a text page"},
		"no text":   {page{200, "<html><body><div id=app></div></body></html>"}, "no readable text"},
	}
	for name, c := range cases {
		s := store(t, web{budgetURL: c.page})
		got, err := s.Add(context.Background(), entry())
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		f := load(t, s, day)
		if got.Finding.Status != Unchecked || !strings.Contains(got.Note, c.note) ||
			f.Items[Funding][0].Status != Unchecked || f.Items[Funding][0].QuoteChecked {
			t.Errorf("%s: added %+v, file %+v", name, got, f.Items[Funding])
		}
	}
}

func TestAddAgainRefreshes(t *testing.T) {
	s := store(t, web{budgetURL: {200, budget}})
	if _, err := s.Add(context.Background(), entry()); err != nil {
		t.Fatal(err)
	}
	s.Today = day.AddDate(0, 0, 10)
	again := entry()
	again.Fact = "the  programme budget grows by 5%."
	got, err := s.Add(context.Background(), again)
	if err != nil {
		t.Fatal(err)
	}
	items := load(t, s, s.Today).Items[Funding]
	if !got.Refreshed || len(items) != 1 || items[0].Checked != "2027-01-04" {
		t.Errorf("refresh: %+v, items %+v", got, items)
	}
	s.Client = web{}
	s.Today = day.AddDate(0, 0, 20)
	got, err = s.Add(context.Background(), entry())
	if err != nil {
		t.Fatal(err)
	}
	items = load(t, s, s.Today).Items[Funding]
	if items[0].Status != Checked || items[0].Checked != "2027-01-04" || !strings.Contains(got.Note, "is kept") {
		t.Errorf("unreadable re-check must keep the checked finding: %+v, items %+v", got, items)
	}
}

func TestAddBadInput(t *testing.T) {
	cases := map[string]func(*Entry){
		"company":     func(e *Entry) { e.Company = "!!" },
		"kind":        func(e *Entry) { e.Kind = "gossip" },
		"fact":        func(e *Entry) { e.Fact = "  " },
		"source":      func(e *Entry) { e.Source = "fho.example.org/budget" },
		"user info":   func(e *Entry) { e.Source = "https://u:p@fho.example.org/" },
		"short quote": func(e *Entry) { e.Quote = "rises by 5 per" },
		"dashes":      func(e *Entry) { e.Quote = "budget - - - - - rises" },
		"date":        func(e *Entry) { e.Dated = "30 November 2026" },
		"future":      func(e *Entry) { e.Dated = "2026-12-26" },
	}
	for name, change := range cases {
		e := entry()
		change(&e)
		if _, err := store(t, web{}).Add(context.Background(), e); !errors.Is(err, ErrInput) {
			t.Errorf("%s: got %v, want ErrInput", name, err)
		}
	}
}
