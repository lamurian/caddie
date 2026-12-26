package paydata

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/source"
)

const testID, testKey = "id-s3cret", "key-s3cret"

func client(f *fakeDoer) Adzuna {
	return Adzuna{Client: f, ID: testID, Key: testKey, Now: fixedNow}
}

var analyst = Query{Country: "NL", What: "data analyst", Where: "Utrecht"}

func TestAdvertsUsesStatedSalariesOnly(t *testing.T) {
	fake := newFake(t, map[string]string{"/nl/search/1?": "adzuna-search.json"})
	f, err := client(fake).Adverts(context.Background(), analyst)
	if err != nil {
		t.Fatal(err)
	}
	// 31000..40000 and 60000; the two predicted 90000+ adverts are left out.
	got := fmt.Sprintln(*f.SampleSize, num(f.Median), f.Range.Low, f.Range.High, f.Estimated)
	if got != "11 36000 31000 60000 false\n" {
		t.Errorf("got %s", got)
	}
	if mean := *f.Mean; mean != 415000.0/11 {
		t.Errorf("mean %v", mean)
	}
	meta := []string{f.Country, f.Location, f.Currency, f.Period, f.Basis, f.Retrieved}
	if strings.Join(meta, " ") != "NL Utrecht EUR year unknown 2026-12-25" {
		t.Errorf("meta %v", meta)
	}
	if !strings.Contains(f.Notes[0], "14 adverts read; 2 with salaries estimated") {
		t.Errorf("notes %v", f.Notes)
	}
	if strings.Contains(f.URL+strings.Join(f.Notes, ""), "s3cret") {
		t.Errorf("key in output: %+v", f)
	}
	if len(fake.calls) != 1 || !strings.Contains(fake.calls[0], "where=Utrecht") {
		t.Errorf("calls %v", fake.calls)
	}
}

func TestAdvertsSmallAndEmptySamples(t *testing.T) {
	fake := newFake(t, map[string]string{"/search/": "adzuna-search-few.json"})
	f, err := client(fake).Adverts(context.Background(), analyst)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(*f.SampleSize, f.Values, f.Mean, f.Median, f.Range) != "2 [45000 55000] <nil> <nil> <nil>" {
		t.Errorf("got %+v", f)
	}
	fake = newFake(t, map[string]string{"/search/": "adzuna-search-predicted.json"})
	if _, err := client(fake).Adverts(context.Background(), analyst); !errors.Is(err, ErrNoData) {
		t.Errorf("only estimates: err %v", err)
	}
}

func TestAdvertsPagesAndDropsRepeats(t *testing.T) {
	ads := make([]string, adzunaPerPage)
	for i := range ads {
		ads[i] = fmt.Sprintf(`{"id":"%d","salary_min":1000,"salary_is_predicted":"0"}`, i)
	}
	full := `{"results":[` + strings.Join(ads, ",") + `]}`
	fake := newFake(t, map[string]string{"/search/": full})
	f, err := client(fake).Adverts(context.Background(), analyst)
	if err != nil {
		t.Fatal(err)
	}
	if len(fake.calls) != adzunaPages || *f.SampleSize != adzunaPerPage {
		t.Errorf("%d calls, %d salaries", len(fake.calls), *f.SampleSize)
	}
}

func TestAdzunaRefusals(t *testing.T) {
	cases := []struct {
		name string
		a    Adzuna
		q    Query
		want error
	}{
		{"no id", Adzuna{Key: testKey}, analyst, ErrNotConfigured},
		{"no key", Adzuna{ID: testID}, analyst, ErrNotConfigured},
		{"country", client(nil), Query{Country: "zz", What: "analyst"}, ErrInput},
		{"no title", client(nil), Query{Country: "nl", What: " "}, ErrInput},
	}
	for _, c := range cases {
		_, err1 := c.a.Adverts(context.Background(), c.q)
		_, err2 := c.a.Histogram(context.Background(), c.q)
		if !errors.Is(err1, c.want) || !errors.Is(err2, c.want) {
			t.Errorf("%s: %v / %v, want %v", c.name, err1, err2, c.want)
		}
	}
}

func TestAdzunaErrorsHideKeys(t *testing.T) {
	for _, route := range []string{"!err", "!500", "not json"} {
		fake := newFake(t, map[string]string{"api.adzuna.com": route})
		_, err1 := client(fake).Adverts(context.Background(), analyst)
		_, err2 := client(fake).Histogram(context.Background(), analyst)
		for _, err := range []error{err1, err2} {
			if !errors.Is(err, source.ErrFetch) || strings.Contains(err.Error(), "s3cret") {
				t.Errorf("%s: %v", route, err)
			}
		}
	}
}
