package salary

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

var scientist = post("Senior Data Scientist", "Acme", "", "Amsterdam, Netherlands", "", "full-time")

func TestBuildSurveyOnly(t *testing.T) {
	r := build(t, Input{Posting: scientist, Client: web(t, eurostatNL)})
	if kinds(r) != "survey survey" || r.Job.Country != "NL" || r.Job.ISCO != "2" || r.Advice != "" {
		t.Fatalf("figures %q, job %+v, missing %+v", kinds(r), r.Job, r.Missing)
	}
	if f := r.Figures[0]; f.Year != 2022 || f.Date != "" || *f.Mean != 67760 || f.Median != nil {
		t.Errorf("got %+v", f)
	}
	if got := reason(r, KindAdverts); !strings.Contains(got, "CADDIE_ADZUNA_APP_ID") {
		t.Errorf("adverts: %q", got)
	}
}

// Fewer than 10 salaries: the values, and no statistics.
func TestBuildSmallSample(t *testing.T) {
	c := web(t, map[string]string{"api.adzuna.com": "adzuna-search-few.json"})
	r := build(t, Input{Posting: scientist, Client: c, AdzunaID: "id", AdzunaKey: "key"})
	f := r.Figures[0]
	if f.Kind != KindAdverts || *f.SampleSize != 2 || len(f.Values) != 2 || f.Mean != nil ||
		f.Median != nil || f.Range != nil {
		t.Errorf("got %+v", f)
	}
	if !strings.Contains(c.calls[0], "what=Senior+Data+Scientist") || !strings.Contains(c.calls[0], "where=Amsterdam") {
		t.Errorf("query %s", c.calls[0])
	}
}

// Adverts that state no salary leave the histogram, labelled as an estimate.
func TestBuildHistogramFallback(t *testing.T) {
	c := web(t, map[string]string{"/search/": "adzuna-search-predicted.json", "/histogram": "adzuna-histogram.json"})
	r := build(t, Input{Posting: scientist, Client: c, AdzunaID: "id", AdzunaKey: "key"})
	if kinds(r) != KindAdverts || !r.Figures[0].Estimated || len(r.Figures[0].Buckets) == 0 {
		t.Fatalf("got %+v", r.Figures)
	}
	if got := reason(r, KindAdverts); !strings.Contains(got, "none states a salary") {
		t.Errorf("the adverts without salaries are not listed: %q", got)
	}
}

// A source that cannot be fetched is a gap, and no key shows anywhere.
func TestBuildFetchFailureHidesKeys(t *testing.T) {
	c := web(t, map[string]string{"api.adzuna.com": "!err", "eurostat": "!err"})
	r := build(t, Input{Posting: scientist, Client: c, AdzunaID: "SECRETID", AdzunaKey: "SECRETKEY"})
	out, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Figures) != 0 || r.Advice != noFigure || strings.Contains(string(out), "SECRET") {
		t.Errorf("got %s", out)
	}
	for _, kind := range []string{KindAdverts, KindSurvey} {
		if got := reason(r, kind); !strings.Contains(got, "fetch failed") {
			t.Errorf("%s: %q", kind, got)
		}
	}
}

func TestBuildOverrides(t *testing.T) {
	p := post("Specialist", "Acme", "", "Amsterdam", "", "")
	r := build(t, Input{Posting: p})
	if got := reason(r, KindSurvey); !strings.Contains(got, "--country") || r.Job.Country != "" {
		t.Errorf("no country: %q", got)
	}
	r = build(t, Input{Posting: p, Country: "nl"})
	if got := reason(r, KindSurvey); !strings.Contains(got, "--isco") {
		t.Errorf("no occupation: %q", got)
	}
	r = build(t, Input{Posting: p, Country: "nl", ISCO: "2120", Client: web(t, eurostatNL)})
	if kinds(r) != "survey survey" || r.Job.ISCO != "2120" {
		t.Errorf("got %q, %+v", kinds(r), r.Job)
	}
	for _, in := range []Input{{Country: "Holland"}, {ISCO: "two"}} {
		in.Posting, in.Today, in.ScaleDir = p, "2026-12-25", "../../pay-scales"
		if _, err := Build(context.Background(), in); !errors.Is(err, ErrInput) {
			t.Errorf("%+v: %v", in, err)
		}
	}
}

// Employee earnings say nothing about a consultancy or an internship, but a
// "consultant" title at a firm is a job.
func TestBuildSurveyForEmployeesOnly(t *testing.T) {
	for _, p := range []Input{
		{Posting: post("Health Data Analyst", "Acme", "", "NL", "", "consultancy")},
		{Posting: post("Analyst Intern", "Acme", "", "Utrecht, Netherlands", "", "")},
		{Posting: post("Consultant - Data Analyst", "United Nations", "un", "Netherlands", "", "")},
	} {
		if got := reason(build(t, p), KindSurvey); !strings.Contains(got, "employees' earnings") {
			t.Errorf("%s: %q", p.Posting.Title, got)
		}
	}
	firm := post("Data Scientist Consultant", "Acme", "", "Netherlands", "", "")
	if r := build(t, Input{Posting: firm, Client: web(t, eurostatNL)}); kinds(r) != "survey survey" {
		t.Errorf("a firm's consultant: %+v", r.Missing)
	}
}

func TestSaveAndLoadReport(t *testing.T) {
	dir := t.TempDir()
	if _, err := LoadReport(dir, "a-job"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
	want := build(t, Input{Posting: scientist, Client: web(t, eurostatNL)})
	if err := Save(dir, want); err != nil {
		t.Fatal(err)
	}
	got, err := LoadReport(dir, "a-job")
	if err != nil || kinds(got) != kinds(want) || got.Job != want.Job {
		t.Errorf("got %+v, %v", got, err)
	}
}
