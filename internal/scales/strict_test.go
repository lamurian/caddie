package scales

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fetchOne fetches one scale and returns what became of it.
func fetchOne(t *testing.T, f *Fetcher, id string) Result {
	t.Helper()
	results, err := f.Fetch(context.Background(), []string{id})
	if len(results) != 1 {
		t.Fatalf("%v: %+v", err, results)
	}
	if (results[0].Status == Failed) != errors.Is(err, ErrNoneFetched) {
		t.Errorf("%+v: %v", results[0], err)
	}
	return results[0]
}

func snapshot(t *testing.T, dir string) string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, e.Name()+"\n"+string(data))
	}
	return strings.Join(out, "")
}

// spoil is one change to a served document that must fail its scale.
type spoil struct{ scale, url, old, new, want string }

var spoiled = []spoil{
	{"un-common-system", unIndex, "/SalaryScales/", "/Other/", "links no salary scale"},
	{"un-common-system", unIndex, "January 2026</a>", "January 2025</a>", "a row of 2026-01"},
	{"un-common-system", unScale, `CATEGORY_ID="D  " GRADE_ID="2  "`, `CATEGORY_ID="D  " GRADE_ID="3  "`, `grade "D-3"`},
	{"un-common-system", unScale, `STEP="4"`, `STEP="14"`, "step"},
	{"un-common-system", unScale, `NET_SAL="31000.000000"`, `NET_SAL="29000.000000"`, "valid scale"},
	{"un-common-system", unScale, `NET_SAL="31000.000000"`, `NET_SAL=""`, "not an amount"},
	{"un-common-system", unScale, `NET_SAL="40000.000000"`, `NET_SAL="30000.000000"`, "not above the grade below"},
	{"un-common-system", paIndex, "CIRC/PAC/999, December", "CIRC/PAC/999, October", "no circular"},
	{"un-common-system", paData, "<Multiplier>80</Multiplier>", "<Multiplier></Multiplier>", "post adjustment row"},
	{"un-common-system", paData, ">Testland AC ", ">Testland AB ", "appears twice"},
	{"un-common-system", paData, ">Austria ", ">Ostria ", "unknown station"},
	{"un-common-system", paData, "<dataroot>", "<other>", "no multipliers"},
	{"un-common-system", dutyData, "Date: October 2026", "", "names no circular and date"},
	{"un-common-system", dutyData, `COUNTRY_NAME="Korea, Republic of"`, `COUNTRY_NAME="Nowhere"`, "unlisted"},
	{"world-bank-group", wbPDF, "Official Use Only\n                 FY27", "Official Use Only\n                 FY28", "two fiscal years"},
	{"world-bank-group", wbPDF, "United States                 GF", "United States                 GZ", `grade "GZ"`},
	{"world-bank-group", wbPDF, "United States                 GF", "Ruritania                     GF", "GF is missing"},
	{"world-bank-group", wbPDF, "United States                 GF", "United States                 GE", "twice"},
	{"world-bank-group", wbPDF, "75,000       80,000      USD", "85,000       80,000      USD", "not in order"},
	{"world-bank-group", wbPDF, "75,000       80,000      USD", "75,000       80,000      EUR", "not USD"},
	{"asian-development-bank", adbIndex, "adb-international-staff-salary-structure", "other", "links no"},
	{"asian-development-bank", adbIntlPDF, "($ per year)", "(per month)", "does not say"},
	{"asian-development-bank", adbIntlPDF, "Effective 1 January 2026", "Effective 1 January 2024", "does not fit"},
	{"asian-development-bank", adbIntlPDF, "TI3      120,000", "TI3      100,000", "not above"},
	{"asian-development-bank", adbIntlPDF, "M3       160,000", "M3       16O,000", "M3 is missing"},
	{"asian-development-bank-hq-local", adbHQPDF, "reflects gross", "reflects net", "does not say"},
}

// Anything unexpected fails the scale with a message, and the good file of
// an earlier fetch stays as it was.
func TestFetchStrict(t *testing.T) {
	good := fetcher(t, site(t))
	if _, err := good.Fetch(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, good.Dir)
	for _, c := range spoiled {
		w := site(t)
		changed := strings.ReplaceAll(w[c.url], c.old, c.new)
		if changed == w[c.url] {
			t.Fatalf("%+v changes nothing", c)
		}
		w[c.url] = changed
		f := *good
		f.Client = w
		f.Today = f.Today.AddDate(0, 0, 1) // a rewrite would change fetched_at
		if r := fetchOne(t, &f, c.scale); r.Status != Failed || !strings.Contains(r.Reason, c.want) {
			t.Errorf("%s %q: %+v", c.scale, c.new, r)
		}
		if snapshot(t, good.Dir) != before {
			t.Fatalf("%s %q changed the files", c.scale, c.new)
		}
	}
}

func TestFetchImplausibleCounts(t *testing.T) {
	w := site(t)
	w[paData] = strings.Split(w[paData], "<dataXML>")[0] + "<dataXML><asofdate>1/Dec/2026</asofdate>" +
		"<originalcount>Austria</originalcount><Multiplier>1</Multiplier></dataXML></dataroot></root>"
	f := fetcher(t, w)
	if r := fetchOne(t, f, "un-common-system"); !strings.Contains(r.Reason, "expected 200 to 300") {
		t.Errorf("%+v", r)
	}
	if got := snapshot(t, f.Dir); got != "" {
		t.Errorf("files written: %s", got)
	}
}

// One source failing does not stop the others; only all failing is an error.
func TestFetchOneFailureKeepsOthers(t *testing.T) {
	w := site(t)
	delete(w, wbPDF)
	f := fetcher(t, w)
	results, err := f.Fetch(context.Background(), nil)
	if err != nil || !strings.Contains(statuses(results), "world-bank-group failed") ||
		!strings.Contains(statuses(results), "un-common-system fetched") {
		t.Errorf("%v: %s", err, statuses(results))
	}
	f.Client = web{}
	results, err = f.Fetch(context.Background(), nil)
	if !errors.Is(err, ErrNoneFetched) || len(results) != 5 {
		t.Errorf("%v: %s", err, statuses(results))
	}
	if r := fetchOne(t, f, "islamic-development-bank"); r.Status != Unavailable {
		t.Errorf("%+v", r)
	}
}

func TestFetchWithoutPDFToText(t *testing.T) {
	f := fetcher(t, site(t))
	f.PDF = nil
	results, err := f.Fetch(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range results {
		pdf := r.Scale != "un-common-system" && r.Scale != "islamic-development-bank"
		if pdf != (r.Status == Failed) || pdf != strings.Contains(r.Reason, "install poppler-utils") {
			t.Errorf("%+v", r)
		}
	}
}

func TestList(t *testing.T) {
	f := fetcher(t, site(t))
	if have, all, err := f.Downloaded(); err != nil || have != 0 || all != 4 {
		t.Errorf("%d of %d, %v", have, all, err)
	}
	if _, err := f.Fetch(context.Background(), []string{"asian-development-bank"}); err != nil {
		t.Fatal(err)
	}
	f.Today = time.Date(2027, time.April, 2, 0, 0, 0, 0, time.UTC)
	entries, err := f.List()
	if err != nil || len(entries) != 5 {
		t.Fatalf("%v: %+v", err, entries)
	}
	e := entries[0]
	if !e.Fetched || e.Effective != "2026-01-01" || e.FetchedAt != "2026-12-25" || e.Source == "" ||
		len(e.Warnings) != 1 || !strings.Contains(e.Warnings[0], "more than 15 months old") {
		t.Errorf("%+v", e)
	}
	if e := entries[1]; e.Fetched || e.Warnings != nil {
		t.Errorf("%+v", e)
	}
}

func TestListDamagedFile(t *testing.T) {
	f := fetcher(t, site(t))
	if err := os.WriteFile(filepath.Join(f.Dir, "world-bank-group.yml"), []byte("name: x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	entries, err := f.List()
	if err != nil || !strings.Contains(strings.Join(entries[4].Warnings, " "), "fetch it again") {
		t.Errorf("%v: %+v", err, entries[4])
	}
}
