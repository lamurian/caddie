package scales

import (
	"context"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/salary"
)

var update = flag.Bool("update", false, "rewrite testdata/scales/fetched")

const fetched = "../../testdata/scales/fetched/"

func statuses(results []Result) string {
	var out []string
	for _, r := range results {
		out = append(out, r.Scale+" "+r.Status)
	}
	return strings.Join(out, ", ")
}

// The fictional documents give the fictional scale files that the other
// packages' tests and the harness check use.
func TestFetchAll(t *testing.T) {
	f := fetcher(t, site(t))
	results, err := f.Fetch(context.Background(), nil)
	want := "asian-development-bank fetched, asian-development-bank-hq-local fetched, " +
		"islamic-development-bank unavailable, un-common-system fetched, world-bank-group fetched"
	if err != nil || statuses(results) != want {
		t.Fatalf("%v: %+v", err, results)
	}
	entries, err := os.ReadDir(f.Dir)
	if err != nil || len(entries) != 6 {
		t.Fatalf("%v: %d files", err, len(entries))
	}
	for _, e := range entries {
		got, err := os.ReadFile(filepath.Join(f.Dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if *update {
			if err := os.WriteFile(fetched+e.Name(), got, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if golden, err := os.ReadFile(fetched + e.Name()); err != nil || string(golden) != string(got) {
			t.Errorf("%s differs from testdata (go test ./internal/scales -update): %v", e.Name(), err)
		}
	}
}

func TestFetchReadsTheDocuments(t *testing.T) {
	f := fetcher(t, site(t))
	if _, err := f.Fetch(context.Background(), []string{"un-common-system"}); err != nil {
		t.Fatal(err)
	}
	un, err := salary.Load(f.Dir, "un-common-system")
	if err != nil {
		t.Fatal(err)
	}
	pa := un.PostAdjustment
	if un.Source != unScale || un.Effective != "2026-01-01" || un.FetchedAt != "2026-12-25" ||
		len(un.Grades) != 7 || len(un.Grades["D-2"].Steps) != 10 || un.Grades["P-3"].Steps[12] != 62000 {
		t.Errorf("%+v", un)
	}
	if pa.Circular != "ICSC/CIRC/PAC/999" || pa.Source != "https://icsc.un.org/Home/GetDataFile/2" ||
		pa.Data != paData || pa.Effective != "2026-12-01" || len(pa.Stations) != 200 ||
		pa.Stations["Switzerland"] != 80 {
		t.Errorf("%+v", pa)
	}
}

func TestFetchReadsTheRanges(t *testing.T) {
	f := fetcher(t, site(t))
	if _, err := f.Fetch(context.Background(), []string{"world-bank-group"}); err != nil {
		t.Fatal(err)
	}
	wb, err := salary.Load(f.Dir, "world-bank-group")
	if err != nil {
		t.Fatal(err)
	}
	if wb.Effective != "2026-07-01" || !strings.HasSuffix(wb.Name, "(FY27)") || len(wb.Grades) != 11 ||
		wb.Grades["GF"].Mid != 75000 {
		t.Errorf("%+v", wb)
	}
}

// Recipes are tracked: they must never hold a figure of a scale.
func TestRecipesHoldNoFigures(t *testing.T) {
	names, err := IDs("../../pay-scales/sources")
	if err != nil || len(names) != 5 {
		t.Fatalf("%v: %v", err, names)
	}
	ids := regexp.MustCompile(`https://\S+|report \d+`) // addresses and document numbers
	number := regexp.MustCompile(`\b\d{5,}\b|\b\d{1,3}(,\d{3})+\b`)
	for _, id := range names {
		r, err := load("../../pay-scales/sources", id)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Grades) != 0 || (r.PostAdjustment != nil && len(r.PostAdjustment.Stations) != 0) {
			t.Errorf("%s holds figures", id)
		}
		data, err := os.ReadFile("../../pay-scales/sources/" + id + ".yml")
		if err != nil {
			t.Fatal(err)
		}
		if found := number.FindString(ids.ReplaceAllString(string(data), "")); found != "" {
			t.Errorf("%s: %q looks like a figure", id, found)
		}
	}
}

func TestFetchUnknownScale(t *testing.T) {
	_, err := fetcher(t, web{}).Fetch(context.Background(), []string{"nothing"})
	if !errors.Is(err, ErrNoRecipe) || !strings.Contains(err.Error(), "un-common-system") {
		t.Errorf("got %v", err)
	}
}
