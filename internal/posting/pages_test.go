package posting

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/source"
)

const (
	adbURL   = "https://www.adb.org/careers/900001"
	whoURL   = "https://careers.who.int/careersection/ex/jobdetail.ftl?job=900003&lang=en"
	unURL    = "https://careers.un.org/jobSearchDescription/900002?language=en"
	unAPI    = "https://careers.un.org/api/public/opening/jo/list/filteredV2/en"
	wbURL    = "https://worldbankgroup.csod.com/ux/ats/careersite/1/home/requisition/900004?c=worldbankgroup"
	isdbURL  = "https://careers.isdb.org/job/Country-Analyst/900005/"
	fixtures = "../../testdata/portals/"
)

// stated is what one organisation's job page states.
type stated struct {
	url, fixture, api                                          string
	title, company, location, grade, contract, deadline, needs string
}

var statedPages = []stated{
	{url: adbURL, fixture: "adb/detail.html", title: "Evaluation Specialist", company: "Asian Development Bank",
		location: "Asian Development Bank Headquarters, Manila, Philippines", grade: "TI1/TI2",
		contract: "fixed term appointment", deadline: "2027-01-04", needs: "- At least 6 years"},
	{url: whoURL, fixture: "who/detail.html", title: "Data Officer", company: "World Health Organization",
		location: "Switzerland-Geneva", grade: "P-4", contract: "Fixed-term appointment",
		deadline: "2027-01-13", needs: "- Training in health data"},
	{url: unURL, api: "un/job.json", fixture: "un/shell.html", title: "PROGRAMME OFFICER, P3",
		company: "United Nations", location: "NAIROBI", grade: "P-3", contract: "Temporary Opportunities",
		deadline: "2027-01-14", needs: "- Five years in programme management"},
	{url: wbURL, fixture: "worldbank/detail.html", title: "Urban Analyst", company: "World Bank Group",
		location: "Washington, DC, US", grade: "GF", contract: "3 years 0 months",
		deadline: "2026-12-29", needs: "- Knowledge of French is desirable"},
	{url: isdbURL, fixture: "isdb/detail.html", title: "Country Analyst", company: "Islamic Development Bank",
		location: "Dakar, Senegal", grade: "E3", contract: "Fixed Term", deadline: "2027-01-10",
		needs: "- Languages: French: Mandatory"},
}

// pageOptions serves one job page, and the job API's answer for it, to a
// workspace that knows the real portal configs.
func pageOptions(t *testing.T, pages fakeDoer) Options {
	t.Helper()
	portals, err := source.LoadAllPortals("../../portals")
	if err != nil {
		t.Fatal(err)
	}
	o := newOptions(t, false)
	o.Client, o.Portals, o.Today = pages, portals, "2026-12-25"
	return o
}

func servePage(t *testing.T, url, fixture, api string) fakeDoer {
	t.Helper()
	read := func(name string) string {
		data, err := os.ReadFile(fixtures + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	pages := fakeDoer{url: read(fixture)}
	if api != "" {
		// The fake takes a body that starts with "<" or a file; JSON is a file.
		pages[unAPI] = fixtures + api
	}
	return pages
}

// Each organisation's page fills every field it states.
func TestSaveFieldsFromRealPages(t *testing.T) {
	for _, c := range statedPages {
		o := pageOptions(t, servePage(t, c.url, c.fixture, c.api))
		res, err := Save(context.Background(), c.url, o)
		if err != nil {
			t.Errorf("%s: %v", c.company, err)
			continue
		}
		p, body := savedPosting(t, res.Path)
		got := []string{p.Title, p.Company, p.Location, p.Grade, p.Contract, p.Deadline, res.Availability}
		want := []string{c.title, c.company, c.location, c.grade, c.contract, c.deadline, "open"}
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", c.company, got, want)
		}
		duties, requirements, _ := strings.Cut(body, "## Requirements")
		requirements, _, _ = strings.Cut(requirements, "## Perks")
		if !strings.Contains(requirements, c.needs) || strings.Contains(duties, c.needs) {
			t.Errorf("%s: requirements lack %q:\n%s", c.company, c.needs, body)
		}
		if len(res.NotStated) != 0 || slices.Contains(res.Missing, "Responsibilities") {
			t.Errorf("%s: missing %v %v", c.company, res.NotStated, res.Missing)
		}
	}
}

// Bulleted qualification and benefit lines of the ADB page are list items
// of their own sections.
func TestSaveTypedBullets(t *testing.T) {
	res, err := Save(context.Background(), adbURL, pageOptions(t, servePage(t, adbURL, "adb/detail.html", "")))
	if err != nil {
		t.Fatal(err)
	}
	_, body := savedPosting(t, res.Path)
	_, perks, _ := strings.Cut(body, "## Perks and benefits")
	if !strings.Contains(perks, "- Retirement plan\n- Paid leave") || strings.ContainsAny(body, "·●") {
		t.Errorf("body:\n%s", body)
	}
}

// A field the page does not state stays empty and is listed.
func TestSaveFieldNotStated(t *testing.T) {
	pages := servePage(t, whoURL, "who/detail.html", "")
	pages[whoURL] = strings.NewReplacer("'P4'", "''", "%3Ch2%3EREMUNERATION", "").Replace(pages[whoURL])
	res, err := Save(context.Background(), whoURL, pageOptions(t, pages))
	if err != nil {
		t.Fatal(err)
	}
	p, _ := savedPosting(t, res.Path)
	if p.Grade != "" || !slices.Equal(res.NotStated, []string{"grade"}) {
		t.Errorf("grade %q, missing_fields %v", p.Grade, res.NotStated)
	}
}

// An empty JavaScript page is refused with advice, never saved empty.
func TestSaveUnreadablePage(t *testing.T) {
	shell := servePage(t, unURL, "un/shell.html", "")
	noJob := fakeDoer{unURL: shell[unURL], unAPI: `<not json>`}
	for name, c := range map[string]struct {
		url   string
		pages fakeDoer
		want  error
	}{
		"World Bank shell": {wbURL, fakeDoer{wbURL: `<html><head><title>Careers</title></head>` +
			`<body><div id="cs-root"></div><script src="a.js"></script></body></html>`}, ErrNoPosting},
		"job API fails":  {unURL, noJob, source.ErrFetch},
		"job not listed": {unURL, fakeDoer{unURL: shell[unURL], unAPI: fixtures + "un/job-none.json"}, ErrNoPosting},
		"other page":     {plainURL, fakeDoer{plainURL: shell[unURL]}, ErrNoPosting},
	} {
		o := pageOptions(t, c.pages)
		_, err := Save(context.Background(), c.url, o)
		if !errors.Is(err, c.want) || !strings.Contains(err.Error(), "could not be read") ||
			!strings.Contains(err.Error(), "posting save --text") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
