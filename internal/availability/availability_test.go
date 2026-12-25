package availability

import (
	"testing"

	"github.com/lamurian/caddie/internal/source"
)

const today = "2026-10-28"

func TestClosingText(t *testing.T) {
	closed := []string{
		"We are no longer accepting applications.",
		"This job is no longer available",
		"Sorry. The position you are looking for is no longer open.",
		"This vacancy has been filled.",
		"This position is now closed",
		"Applications are now closed",
		"Applications for this role have closed.",
		"The application period is closed.",
		"The deadline for applications has passed",
		"Applications closed",
		"This job has expired!",
		"Heading\nPosition filled\nMore text",
		"We’re hiring. This role was filled.",
		"This job opening is no longer available.",
		"This vacancy has closed, thank you for your interest.",
	}
	for _, text := range closed {
		if closingText(text) == "" {
			t.Errorf("%q: not read as closed", text)
		}
	}
	open := []string{
		"Applications will be closed on 5 March.",
		"You will design closed-loop controllers for this role.",
		"This role is closed-loop control engineering.",
		"Once the position has been filled, we will write to you.",
		"We review applications until the position is filled.",
		"If this vacancy has been filled we keep your CV.",
		"We are no longer accepting applications by post.",
		"We are no longer accepting applications from agencies.",
		"This role is closed to external agencies.",
		"Are applications closed? No, apply today.",
		"Are you sure this job is closed?",
		"The office is closed on Fridays.",
		"The position is filled on a rolling basis",
		"This role has closed ten enterprise deals.",
		"Applications may be closed early.",
	}
	for _, text := range open {
		if said := closingText(text); said != "" {
			t.Errorf("%q: read as closed (%q)", text, said)
		}
	}
}

func page(url string, d source.Detail) *Page { return &Page{URL: url, Detail: d} }

func job(src, deadline string) source.Job {
	return source.Job{Source: src, Company: "Acme", Deadline: deadline}
}

var assessCases = []struct {
	name string
	in   Input
	want string
}{
	{"gone", Input{Page: &Page{URL: "https://a.example/j", Gone: 410}}, Closed},
	{"closing text", Input{Page: page("https://a.example/j", source.Detail{
		Text: "This job is closed"})}, Closed},
	{"closing text in a board description", Input{Page: page("https://jobs.lever.co/g/0f8e7d6c-5b4a-4321-9876-0123456789ab",
		source.Detail{HTML: "<p>We are no longer accepting applications.</p>"})}, Closed},
	{"past validThrough on an unknown host", Input{Job: job(source.Web, "2026-10-27"),
		Page: page("https://a.example/j", source.Detail{})}, Closed},
	{"past stated deadline on a job board", Input{Job: job(source.Adzuna, ""),
		Page: page("https://www.adzuna.nl/j", source.Detail{Text: "Apply by 1 October 2026"})}, Closed},
	{"past listed deadline", Input{Job: job("portal:x", "2026-10-01"), Listed: true}, Closed},
	{"deadline today, stated", Input{Page: page("https://a.example/j",
		source.Detail{Text: "Closing date: 28 October 2026"})}, Open},
	{"validThrough alone on an unknown host", Input{Job: job(source.Web, "2026-12-01"),
		Page: page("https://a.example/j", source.Detail{})}, Unconfirmed},
	{"future deadline on a job board", Input{Job: job(source.Web, "2026-12-01"),
		Page: page("https://nl.linkedin.com/jobs/1", source.Detail{Text: "Apply by 1 December 2026"})}, Unconfirmed},
	{"remembered aggregator", Input{Job: job(source.Remotive, "2026-12-01"),
		Page: page("https://a.example/j", source.Detail{Text: "Apply by 1 December 2026"})}, Unconfirmed},
	{"page that merely loads", Input{Page: page("https://a.example/j",
		source.Detail{Text: "We are hiring."})}, Unconfirmed},
	{"employer listing without deadline", Input{Job: job("portal:who", ""), Listed: true}, Open},
	{"board listing", Input{Job: job(source.Greenhouse, ""), Listed: true}, Open},
	{"aggregator listing", Input{Job: job(source.Arbeitnow, "2026-12-01"), Listed: true}, Unconfirmed},
	{"known past deadline", Input{Known: "2026-10-01",
		Page: page("https://a.example/j", source.Detail{})}, Closed},
	{"known future deadline", Input{Known: "2026-12-01",
		Page: page("https://a.example/j", source.Detail{})}, Unconfirmed},
	{"new deadline beats the known one", Input{Known: "2026-10-01", Page: page("https://a.example/j",
		source.Detail{Text: "Deadline: 1 December 2026"})}, Open},
}

func TestAssess(t *testing.T) {
	for _, c := range assessCases {
		c.in.Today = today
		got := Assess(c.in)
		if got.Status != c.want || got.Evidence == "" {
			t.Errorf("%s: %+v, want %s", c.name, got, c.want)
		}
	}
}

func TestEvidenceNamesTheSource(t *testing.T) {
	got := Assess(Input{Today: today, Page: page("https://a.example/j?key=secret",
		source.Detail{Text: "This job is closed."})})
	if want := `a.example/j says "this job is closed"`; got.Evidence != want {
		t.Errorf("evidence = %q, want %q", got.Evidence, want)
	}
}
