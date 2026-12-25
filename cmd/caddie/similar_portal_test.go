package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/similar"
)

// portalWorkspace makes a workspace whose portals/ holds the given configs
// from testdata/portals/ (name → source file).
func portalWorkspace(t *testing.T, prefs string, configs map[string]string) map[string]string {
	t.Helper()
	vars := newWorkspace(t, prefs)
	dir := filepath.Join(vars["CADDIE_WORKSPACE"], "portals")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	for name, src := range configs {
		data, err := os.ReadFile(filepath.Join("../../testdata/portals", src))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name+".yml"), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return vars
}

// trackedPortal is a workspace with the repo's own portals/<org>.yml, not
// enabled in preferences: a seed's employer is read all the same.
func trackedPortal(t *testing.T, org string) map[string]string {
	t.Helper()
	// The path is relative to testdata/portals/.
	return portalWorkspace(t, "", map[string]string{org: "../../portals/" + org + ".yml"})
}

type portalCase struct {
	org, company, title, location, listing, recorded string
	pages, order                                     []string // order: the IDs, best first
}

const (
	whoJob = "https://careers.who.int/careersection/ex/jobdetail.ftl?lang=en&job="
	unJob  = "https://careers.un.org/jobSearchDescription/"
)

var portalCases = []portalCase{
	{org: "who", company: "World Health Organization", title: "Technical Officer, Disease Surveillance (P4)",
		location: "Geneva, Switzerland", recorded: "../portals/who/listing.json",
		listing: "https://careers.who.int/careersection/rest/jobboard/searchjobs?lang=en&portal=101430233",
		pages: []string{"https://careers.who.int/careersection/ex/jobdetail.ftl?job=2690101&lang=en",
			"https://careers.who.int/careersection/ex/jobdetail.ftl?job=2690104&lang=en"},
		order: []string{"portal:who:2690101"}},
	{org: "un", company: "United Nations", title: "Programme Management Officer, Economic Affairs, P3",
		location: "Nairobi", recorded: "../portals/un/listing.json",
		listing: "https://careers.un.org/api/public/opening/jo/list/filteredV2/en",
		pages: []string{unJob + "900101?language=en", unJob + "900102?language=en",
			unJob + "900103?language=en"},
		order: []string{"portal:un:900101", "portal:un:900103"}},
	// 990104 is a plain officer too, but shares no subject and no grade.
	{org: "adb", company: "Asian Development Bank", title: "Infrastructure Finance Specialist",
		location: "Manila", recorded: "../portals/adb/listing.html",
		listing: "https://www.adb.org/work-with-us/careers/current-opportunities",
		pages:   []string{"https://www.adb.org/careers/990101", "https://www.adb.org/careers/990104"},
		order:   []string{"portal:adb:990101", "portal:adb:990104"}},
}

// The tracked portal configs, run against their recorded listings.
func TestSimilarTrackedPortals(t *testing.T) {
	for _, c := range portalCases {
		t.Run(c.org, func(t *testing.T) {
			vars := trackedPortal(t, c.org)
			savePosting(t, vars, "seed", c.title, c.company, "", c.location)
			client := fakeHTTP{c.listing: c.recorded}
			for _, p := range c.pages {
				client[p] = "job-plain.html"
			}
			res, r := similarRun(t, vars, client, "seed")
			if r.code != exitOK || !reflect.DeepEqual(matchIDs(res), c.order) {
				t.Fatalf("exit %d: %v, want %v\n%s%s", r.code, matchIDs(res), c.order, r.stdout, r.stderr)
			}
			for _, m := range res.Results {
				assertOpenEmployerJob(t, m, c.company)
			}
		})
	}
}

func assertOpenEmployerJob(t *testing.T, m *similar.Match, company string) {
	t.Helper()
	if !m.SameEmployer || m.Company != company || m.Availability != "open" ||
		!strings.Contains(m.Evidence, "current entry in the "+company+" job listing") {
		t.Errorf("%s: %+v", m.ID, m)
	}
}

const bainJob = "https://www.bain.com/careers/find-a-role/position/?jobid=70101"

// The tracked portals/bain.yml is discovery-only: `similar` skips its listing
// with a notice, and `posting save` on a job page takes the portal's source,
// ID and ats.
func TestSimilarSkippedPortal(t *testing.T) {
	// Only the recorded job page is served: the listing must not be called.
	bainHTTP := fakeHTTP{bainJob: "../portals/bain/detail-70101.html"}
	vars := trackedPortal(t, "bain")
	r := runWith(t, vars, bainHTTP, "posting", "save", bainJob)
	if r.code != exitOK || !strings.Contains(r.stdout, `"id": "portal:bain:70101"`) {
		t.Fatalf("save: exit %d: %s%s", r.code, r.stdout, r.stderr)
	}
	slug := "associate-consultant-fictional-practice-at-bain-company"
	got, _ := os.ReadFile(filepath.Join(vars["CADDIE_WORKSPACE"], "postings", slug+".md"))
	for _, want := range []string{"source: portal:bain\n", "ats: bespoke\n", "ats_host: www.bain.com\n"} {
		if !strings.Contains(string(got), want) {
			t.Errorf("posting lacks %q:\n%s", want, got)
		}
	}
	r = runWith(t, vars, bainHTTP, "similar", slug)
	if r.code != exitOK || !strings.Contains(r.stdout, `"results": []`) ||
		!strings.Contains(r.stdout, "portal:bain: skipped: the listing API refuses direct access") {
		t.Errorf("similar: exit %d: %s%s", r.code, r.stdout, r.stderr)
	}
}

func TestSimilarInvalidPortalConfig(t *testing.T) {
	vars := portalWorkspace(t, "sources: {portals: [bad]}\n",
		map[string]string{"bad": "invalid/missing-listing-url.yml"})
	savePosting(t, vars, "seed", "Analyst", "Acme", "", "")
	r := runCaddie(t, vars, "similar", "seed")
	if r.code != exitConfig || !strings.Contains(r.stderr, filepath.Join("portals", "bad.yml")+": listing_url: required") {
		t.Errorf("got %+v", r)
	}
}
