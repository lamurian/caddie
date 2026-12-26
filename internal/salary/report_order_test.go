package salary

import (
	"encoding/json"
	"strings"
	"testing"
)

// Every source answers, in the order of ADR 0036, and nothing is merged.
func TestBuildSourceOrder(t *testing.T) {
	routes := map[string]string{"api.adzuna.com": "adzuna-search.json"}
	for k, v := range eurostatNL {
		routes[k] = v
	}
	p := post("Data Scientist (P-4)", "World Health Organization", "who", "Amsterdam, Netherlands", "P-4", "")
	p.SalaryMin, p.SalaryMax, p.SalaryCurrency, p.SalaryPeriod = 70000, 80000, "EUR", "year"
	r := build(t, Input{Posting: p, Client: web(t, routes), AdzunaID: "id", AdzunaKey: "key"})
	if got := kinds(r); got != "posting pay_scale adverts survey survey" || r.Advice != "" || len(r.Missing) != 0 {
		t.Fatalf("figures %q, advice %q, missing %+v", got, r.Advice, r.Missing)
	}
	for _, f := range r.Figures {
		checkLabels(t, f)
	}
	bases := []string{r.Figures[0].Basis, r.Figures[1].Basis, r.Figures[2].Basis, r.Figures[3].Basis}
	if got := strings.Join(bases, " "); got != "unknown net unknown gross" || r.Figures[1].Currency != "USD" {
		t.Errorf("bases %q, scale currency %q", got, r.Figures[1].Currency)
	}
}

// checkLabels fails a figure that does not say where it is from.
func checkLabels(t *testing.T, f Figure) {
	t.Helper()
	for _, label := range []string{f.Source, f.Basis, f.Currency, f.Period} {
		if label == "" {
			t.Errorf("figure lacks a label: %+v", f)
		}
	}
	if (f.URL == "" && f.Kind != KindPosting) || (f.Date == "" && f.Year == 0) {
		t.Errorf("figure lacks a URL or date: %+v", f)
	}
}

// A pay scale gives the take-home range and steps, never a mean or median.
func TestBuildUNScale(t *testing.T) {
	p := post("Epidemiologist (P-4)", "World Health Organization", "who", "Geneva, Switzerland", "P-4", "fixed-term")
	r := build(t, Input{Posting: p})
	f := r.Figures[0]
	// 60000 and 72000 net base, post adjustment 80 per cent.
	if f.Kind != KindPayScale || f.Range.Low != 108000 || f.Range.High != 129600 || f.Scale.Entry.TakeHome != 108000 {
		t.Errorf("got %+v %+v", f.Range, f.Scale)
	}
	out, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	if s := string(out); strings.Contains(s, `"mean"`) || strings.Contains(s, `"median"`) {
		t.Errorf("a pay scale has statistics: %s", s)
	}
	if !strings.Contains(strings.Join(f.Notes, " "), "entry step 1") {
		t.Errorf("notes %q", f.Notes)
	}
}

func TestBuildUnknownStationGivesBaseOnly(t *testing.T) {
	r := build(t, Input{Posting: post("Analyst", "United Nations", "un", "Atlantis", "P-3", "")})
	f := r.Figures[0]
	if f.Range.Low != 50000 || !strings.HasSuffix(f.Range.Of, "net base") || f.Scale.PostAdjustment.Known {
		t.Errorf("got %+v", f.Range)
	}
	if !strings.Contains(strings.Join(f.Notes, " "), "take-home pay is not known") {
		t.Errorf("notes %q", f.Notes)
	}
}

func TestBuildScaleGaps(t *testing.T) {
	cases := []struct {
		title, company, portal, location, grade, contract, want string
	}{
		{"Consultant - Data", "United Nations", "un", "Geneva", "", "", "excludes consultancy"},
		{"Analyst", "United Nations", "un", "Geneva", "P-3", "Consultancy, 6 months", "excludes consultancy"},
		{"Data Intern", "United Nations", "un", "Geneva", "", "", "excludes internship"},
		{"Driver", "United Nations", "un", "Geneva", "G-4", "", "excludes general-service"},
		{"Analyst", "United Nations", "un", "Geneva", "", "national position", "excludes local-staff"},
		{"Economist", "World Bank Group", "worldbank", "Dhaka, Bangladesh", "GG", "",
			"the published scale covers Washington DC only"},
		{"Economist", "World Bank Group", "worldbank", "Washington, DC", "", "", "states no grade; the scale lists GA, GB"},
		{"Economist", "Asian Development Bank", "adb", "Manila", "XX9", "", "grade not on this pay scale"},
		{"Economist", "Asian Development Bank", "adb", "Dhaka", "TL4", "", "covers Manila only"},
		{"Economist", "Asian Development Bank", "adb", "Manila", "TI2", "national staff", `excludes "national staff"`},
		{"Specialist (P-4)", "Islamic Development Bank", "isdb", "Jeddah", "P4", "", "no pay scale is published"},
		{"Specialist (P-3)", "Islamic Development Bank", "", "Jeddah", "P3", "", "no pay scale is published"},
		{"Analyst", "UNICEF", "", "Geneva, Switzerland", "P-3", "", "no portals/ config matches"},
		{"Analyst", "Acme", "bcg", "Geneva", "P-3", "", "portals/bcg.yml names no pay scale"},
	}
	for _, c := range cases {
		r := build(t, Input{Posting: post(c.title, c.company, c.portal, c.location, c.grade, c.contract)})
		if got := reason(r, KindPayScale); !strings.Contains(got, c.want) || strings.Contains(kinds(r), KindPayScale) {
			t.Errorf("%s %s %q %q: reason %q, figures %q; want %q", c.company, c.title, c.grade, c.contract,
				got, kinds(r), c.want)
		}
	}
}

// IsDB's P3 and P4 look like UN grades; its postings never get UN figures.
func TestBuildIsDBNeverOnUNScale(t *testing.T) {
	byURL := post("Specialist (P-4)", "IsDB", "", "Jeddah", "P-4", "")
	byURL.URL = "https://careers.isdb.org/job/Jeddah-Specialist/123/"
	for _, p := range []Input{
		{Posting: post("Specialist (P-4)", "Islamic Development Bank", "isdb", "Geneva, Switzerland", "P4", "")},
		{Posting: byURL},
	} {
		r := build(t, p)
		out, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		if r.Job.Portal != "isdb" || len(r.Figures) != 0 || r.Advice != noFigure ||
			strings.Contains(string(out), "UN common system") || strings.Contains(string(out), "icsc") {
			t.Errorf("got %s", out)
		}
	}
}

func TestBuildConditionalStation(t *testing.T) {
	for _, location := range []string{"", "Remote", "United States", "Washington, DC; Chennai, India"} {
		r := build(t, Input{Posting: post("Economist", "World Bank Group", "worldbank", location, "GG", "")})
		if len(r.Figures) != 1 || !strings.Contains(r.Figures[0].Conditional, "only if the post is in Washington DC") {
			t.Errorf("%q: %+v, %q", location, r.Figures, reason(r, KindPayScale))
		}
	}
	r := build(t, Input{Posting: post("Economist", "World Bank Group", "", "Washington, D.C.", "GG", "")})
	if len(r.Figures) != 1 || r.Figures[0].Conditional != "" || r.Figures[0].Scale.Midpoint.Amount != 85000 {
		t.Errorf("by company name: %+v", r.Figures)
	}
}

func TestBuildPostingSalaryOnly(t *testing.T) {
	p := post("Gardener", "Acme", "", "", "", "")
	p.SalaryMax = 30000
	r := build(t, Input{Posting: p})
	f := r.Figures[0]
	if kinds(r) != KindPosting || f.Range.Low != 30000 || f.Range.High != 30000 || f.Currency != notStated ||
		f.Period != notStated || r.Advice != "" || len(r.Missing) != 3 {
		t.Errorf("got %+v, missing %+v", r.Figures, r.Missing)
	}
}
