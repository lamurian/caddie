package availability

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/source"
)

// web serves a body per URL: inline when it starts with "<", else a file.
// A number is a status; an unknown URL fails the request.
type web map[string]string

var statuses = map[string]int{"404": 404, "410": 410, "500": 500}

func (w web) Do(req *http.Request) (*http.Response, error) {
	body, ok := w[req.URL.String()]
	if !ok {
		return nil, errors.New("connection refused")
	}
	status, data := http.StatusOK, []byte(body)
	if code, ok := statuses[body]; ok {
		status, data = code, nil
	} else if !strings.HasPrefix(body, "<") {
		var err error
		if data, err = os.ReadFile(body); err != nil {
			return nil, err
		}
	}
	return &http.Response{StatusCode: status, Body: io.NopCloser(bytes.NewReader(data))}, nil
}

func portals(t *testing.T, names ...string) []source.Portal {
	t.Helper()
	var out []source.Portal
	for _, n := range names {
		p, err := source.LoadPortal("../../portals/" + n + ".yml")
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, p)
	}
	return out
}

const (
	whoList = "https://careers.who.int/careersection/rest/jobboard/searchjobs?lang=en&portal=101430233"
	whoJob  = "https://careers.who.int/careersection/ex/jobdetail.ftl?lang=en&job="
	whoPage = "https://careers.who.int/careersection/ex/jobdetail.ftl?job=2690101&lang=en"
	shell   = "<html><title>Job</title><body></body></html>"
)

// assess looks rawURL up and assesses it with the known deadline.
func assess(t *testing.T, w web, ps []source.Portal, rawURL, known string) (Result, error) {
	t.Helper()
	page, err := Look(context.Background(), w, ps, rawURL)
	if err != nil {
		t.Fatal(err)
	}
	job := page.Detail.Job
	return page.Assess(context.Background(), w, job, known, today)
}

// A job in WHO's current listing is open although WHO states no deadline.
// A recorded deadline that has passed still closes it.
func TestPortalListing(t *testing.T) {
	w := web{whoPage: shell, whoList: "../../testdata/portals/who/listing.json"}
	got, err := assess(t, w, portals(t, "who"), whoPage, "")
	want := "current entry in the World Health Organization job listing"
	if err != nil || got.Status != Open || got.Evidence != want {
		t.Errorf("%+v, %v", got, err)
	}
	got, err = assess(t, w, portals(t, "who"), whoPage, "2026-10-01")
	if err != nil || got.Status != Closed || got.Deadline != "2026-10-01" {
		t.Errorf("past recorded deadline: %+v, %v", got, err)
	}
}

// A listing deadline is newer than the recorded one: an extended job is open.
func TestPortalListingExtends(t *testing.T) {
	u := "https://careers.un.org/jobSearchDescription/900101?language=en"
	list := "https://careers.un.org/api/public/opening/jo/list/filteredV2/en"
	w := web{u: shell, list: "../../testdata/portals/un/listing.json"}
	got, err := assess(t, w, portals(t, "un"), u, "2026-10-01")
	if err != nil || got.Status != Open || got.Deadline != "2026-11-27" {
		t.Errorf("%+v, %v", got, err)
	}
}

func TestPortalListingMisses(t *testing.T) {
	gone := whoJob + "1"
	w := web{gone: shell, whoList: "../../testdata/portals/who/listing.json"}
	got, err := assess(t, w, []source.Portal{}, gone, "")
	if err != nil || got.Status != Unconfirmed {
		t.Errorf("no config: %+v, %v", got, err)
	}
	page := "https://careers.who.int/careersection/ex/jobdetail.ftl?job=1&lang=en"
	w[page] = shell
	got, err = assess(t, w, portals(t, "who"), page, "")
	if err != nil || got.Status != Unconfirmed || !strings.Contains(got.Evidence, "not in the World Health") {
		t.Errorf("not listed: %+v, %v", got, err)
	}
	delete(w, whoList)
	got, err = assess(t, w, portals(t, "who"), page, "")
	if !errors.Is(err, source.ErrFetch) || got.Status != Unconfirmed ||
		!strings.Contains(got.Evidence, "could not be read") {
		t.Errorf("listing down: %+v, %v", got, err)
	}
}

func TestSkippedPortalListingIsNotFetched(t *testing.T) {
	u := "https://worldbankgroup.csod.com/ux/ats/careersite/1/home/requisition/7?c=worldbankgroup"
	got, err := assess(t, web{u: shell}, portals(t, "worldbank"), u, "")
	if err != nil || got.Status != Unconfirmed || !strings.Contains(got.Evidence, "needs JavaScript") {
		t.Errorf("%+v, %v", got, err)
	}
}

// A UN page's UTC validThrough is read in New York time (ADR 0029).
func TestPortalPageTimeZone(t *testing.T) {
	u := "https://careers.un.org/jobSearchDescription/1?language=en"
	doc := `<html><body><script type="application/ld+json">{"@type":"JobPosting","title":"Officer",` +
		`"validThrough":"2026-10-28T03:59:59Z"}</script></body></html>`
	got, err := assess(t, web{u: doc}, portals(t, "un"), u, "")
	if err != nil || got.Status != Closed || got.Deadline != "2026-10-27" {
		t.Errorf("%+v, %v", got, err)
	}
}

func TestLook(t *testing.T) {
	w := web{"https://a.example/404": "404", "https://a.example/410": "410", "https://a.example/500": "500"}
	for u, code := range map[string]int{"https://a.example/404": 404, "https://a.example/410": 410} {
		p, err := Look(context.Background(), w, nil, u)
		if err != nil || p.Gone != code {
			t.Errorf("%s: %+v, %v", u, p, err)
		}
	}
	for _, u := range []string{"https://a.example/500", "https://a.example/down"} {
		if _, err := Look(context.Background(), w, nil, u); !errors.Is(err, source.ErrFetch) {
			t.Errorf("%s: %v", u, err)
		}
	}
}
