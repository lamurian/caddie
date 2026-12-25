package paydata

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/source"
)

const (
	ses22URL = eurostatBase + "earn_ses22_49?lang=en&geo=NL&isco08=OC2&sex=T&nace_r2=B-S_X_O" +
		"&unit=EUR&sizeclas=GE10&indic_se=ERN"
	annualURL = eurostatBase + "earn_ses_annual?lang=en&geo=NL&isco08=OC2&sex=T&nace_r2=B-S_X_O" +
		"&age=TOTAL&worktime=TOT_FTE&indic_se=MEAN_E_EUR&indic_se=MED_E_EUR" +
		"&indic_se=D1_E_EUR&indic_se=D9_E_EUR&sinceTimePeriod=2018"
)

func earnings(t *testing.T, country, isco string, routes map[string]string) ([]Figure, *fakeDoer, error) {
	t.Helper()
	fake := newFake(t, routes)
	figs, err := Eurostat{Client: fake, Now: fixedNow}.Earnings(context.Background(), country, isco)
	return figs, fake, err
}

// line is a figure's year and numbers on one line.
func line(f Figure) string {
	s := fmt.Sprint(f.Year, " mean ", num(f.Mean), " median ", num(f.Median))
	if f.Range != nil {
		s += fmt.Sprint(" deciles ", f.Range.Low, " ", f.Range.High)
	}
	return s
}

func TestEarnings(t *testing.T) {
	figs, fake, err := earnings(t, "nl", "2120", map[string]string{
		ses22URL: "eurostat-ses22-NL.json", annualURL: "eurostat-annual-NL.json"})
	if err != nil {
		t.Fatalf("%v (calls %v)", err, fake.calls)
	}
	want := []string{
		"2022 mean 67760 median absent",
		"2018 mean 60223 median 53595 deciles 34589 88076",
	}
	if len(figs) != 2 || line(figs[0]) != want[0] || line(figs[1]) != want[1] {
		t.Fatalf("got %+v", figs)
	}
	for _, f := range figs {
		meta := fmt.Sprintln(f.Country, f.Currency, f.Period, f.Basis, f.Retrieved, f.Estimated, f.SampleSize)
		if meta != "NL EUR year gross 2026-12-25 false <nil>\n" || !strings.HasPrefix(f.URL, eurostatBase) {
			t.Errorf("meta %q, url %s", meta, f.URL)
		}
	}
}

func TestEarningsTakesNewestYearWithAMedian(t *testing.T) {
	figs, _, err := earnings(t, "CY", "OC2", map[string]string{
		"earn_ses22_49": "eurostat-ses22-US.json", "earn_ses_annual": "eurostat-annual-CY.json"})
	if err != nil {
		t.Fatal(err)
	}
	if len(figs) != 1 || !strings.HasPrefix(line(figs[0]), "2022 mean 41771 median 36250") {
		t.Fatalf("got %+v", figs)
	}
}

func TestEarningsFlagsEstimates(t *testing.T) {
	body := `{"id":["indic_se","time"],"size":[1,1],"value":{"0":100},"status":{"0":"e"},` +
		`"dimension":{"indic_se":{"category":{"index":{"ERN":0}}},"time":{"category":{"index":{"2022":0}}}}}`
	figs, _, err := earnings(t, "NL", "2", map[string]string{
		"earn_ses22_49": body, "earn_ses_annual": "eurostat-annual-US.json"})
	if err != nil {
		t.Fatal(err)
	}
	if len(figs) != 1 || !figs[0].Estimated || !strings.Contains(fmt.Sprint(figs[0].Notes), "Eurostat flag: e") {
		t.Fatalf("got %+v", figs)
	}
}

func TestEarningsErrors(t *testing.T) {
	none := map[string]string{
		"earn_ses22_49": "eurostat-ses22-US.json", "earn_ses_annual": "eurostat-annual-US.json"}
	cases := []struct {
		country, isco string
		routes        map[string]string
		want          error
		url           string
	}{
		{"US", "2", none, ErrNoData, "geo=US&"},
		{"GR", "0110", none, ErrNoData, "geo=EL&isco08=OC0&"},
		{"gb", "OC25", none, ErrNoData, "geo=UK&isco08=OC2&"},
		{"NL", "2", map[string]string{"eurostat": "!500"}, source.ErrFetch, "geo=NL"},
		{"NL", "analyst", nil, ErrInput, ""},
		{"NL", "21200", nil, ErrInput, ""},
		{"NL", "", nil, ErrInput, ""},
		{"NLD", "2", nil, ErrInput, ""},
		{"N&", "2", nil, ErrInput, ""},
	}
	for _, c := range cases {
		_, fake, err := earnings(t, c.country, c.isco, c.routes)
		if !errors.Is(err, c.want) {
			t.Errorf("%s %q: %v, want %v", c.country, c.isco, err, c.want)
		}
		if got := strings.Join(fake.calls, " "); !strings.Contains(got, c.url) || (c.url == "") != (got == "") {
			t.Errorf("%s %q: calls %q", c.country, c.isco, got)
		}
	}
}

func TestCellNeedsEveryDimension(t *testing.T) {
	s := jsonStat{ID: []string{"geo"}, Size: []int{2}, Value: map[string]float64{"0": 1}}
	if v, _ := s.cell(nil); v != nil {
		t.Errorf("unnamed dimension of size 2: got %v", *v)
	}
	if v, _ := s.cell(map[string]string{"geo": "NL"}); v != nil {
		t.Errorf("unknown category: got %v", *v)
	}
}
