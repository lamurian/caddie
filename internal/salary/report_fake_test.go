package salary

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

// payWeb answers by the first route whose key the URL contains: a fixture in
// testdata/paydata, or "!err", a transport error that repeats the URL.
type payWeb struct {
	t      *testing.T
	routes map[string]string
	calls  []string
}

func (w *payWeb) Do(req *http.Request) (*http.Response, error) {
	u := req.URL.String()
	w.calls = append(w.calls, u)
	for part, route := range w.routes {
		if !strings.Contains(u, part) {
			continue
		}
		if route == "!err" {
			return nil, errors.New("dial " + u + ": connection refused")
		}
		data, err := os.ReadFile(filepath.Join("../../testdata/paydata", route))
		if err != nil {
			w.t.Fatal(err)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(data))}, nil
	}
	return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody}, nil
}

func web(t *testing.T, routes map[string]string) *payWeb { return &payWeb{t: t, routes: routes} }

var eurostatNL = map[string]string{
	"earn_ses22_49": "eurostat-ses22-NL.json", "earn_ses_annual": "eurostat-annual-NL.json",
}

// post is a fictional posting; portal is "" for one from no portal.
func post(title, company, portal, location, grade, contract string) workspace.Posting {
	p := workspace.Posting{Slug: "a-job", Title: title, Company: company, Location: location,
		Grade: grade, Contract: contract, SavedAt: "2026-12-25", Source: "manual"}
	if portal != "" {
		p.Source = "portal:" + portal
	}
	return p
}

// The shipped recipes and portals, and fictional fetched scales.
const (
	testScales  = "../../testdata/scales/fetched"
	testRecipes = "../../pay-scales/sources"
)

// build runs Build with them; in may name another ScaleDir.
func build(t *testing.T, in Input) Report {
	t.Helper()
	portals, err := source.LoadAllPortals("../../portals")
	if err != nil {
		t.Fatal(err)
	}
	in.Today, in.RecipeDir, in.Portals = "2026-12-25", testRecipes, portals
	if in.ScaleDir == "" {
		in.ScaleDir = testScales
	}
	if in.Client == nil {
		in.Client = web(t, nil)
	}
	r, err := Build(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func kinds(r Report) string {
	var out []string
	for _, f := range r.Figures {
		out = append(out, f.Kind)
	}
	return strings.Join(out, " ")
}

// reason is why the sources of one kind gave no figure.
func reason(r Report, kind string) string {
	var out []string
	for _, g := range r.Missing {
		if g.Kind == kind {
			out = append(out, g.Reason)
		}
	}
	return strings.Join(out, " | ")
}
