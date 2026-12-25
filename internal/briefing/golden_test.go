package briefing

import (
	"errors"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/fit"
	"github.com/lamurian/caddie/internal/salary"
)

var update = flag.Bool("update", false, "rewrite the golden files")

const golden = "../../testdata/golden/briefing-" + testSlug + ".md"

func TestGoldenPage(t *testing.T) {
	o := fixture(t)
	res, page := brief(t, o)
	if *update {
		put(t, golden, []byte(page))
	}
	if want := string(read(t, golden)); page != want {
		t.Errorf("page differs from %s:\n%s", golden, page)
	}
	want := Result{Slug: testSlug, Path: "briefings/" + testSlug + ".md", At: today,
		Decision: Decision{Verdict: AskFirst, Rule: RuleFamilyUnknown,
			Reason:        "A required family need is not known: international school nearby.",
			AlsoApplies:   []string{},
			OpenQuestions: []string{"family need not known: international school nearby"}},
		NextRound: "competitive", Acceptance: "stretch", OutOfDate: []string{},
		EmptySlots: []string{"career", "leverage", "documents", "contact"}}
	if !reflect.DeepEqual(res, want) {
		t.Errorf("result %+v", res)
	}
	again, second := brief(t, o)
	if second != page || !reflect.DeepEqual(again, res) {
		t.Errorf("the same inputs gave another page:\n%s", second)
	}
	info, err := os.Stat(filepath.Join(o.Layout.Root, res.Path))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("page mode: %v %v", info.Mode(), err)
	}
}

func TestMissingInputs(t *testing.T) {
	const fitRun = "run `caddie fit " + testSlug + " --table -`"
	const payRun = "run `caddie salary " + testSlug + "`"
	o := fixture(t)
	fitFile := filepath.Join(o.Layout.State, fit.Dir, testSlug+".json")
	payFile := filepath.Join(o.Layout.State, salary.ResultDir, testSlug+".json")
	saved := read(t, fitFile)
	cases := []struct {
		name, remove string
		sentinels    []error
		commands     []string
	}{
		{"fit", fitFile, []error{fit.ErrNotFound}, []string{fitRun}},
		{"both", payFile, []error{fit.ErrNotFound, salary.ErrNotFound}, []string{fitRun, payRun}},
		{"salary", "", []error{salary.ErrNotFound}, []string{payRun}},
	}
	for _, c := range cases {
		if c.remove == "" {
			put(t, fitFile, saved)
		} else if err := os.Remove(c.remove); err != nil {
			t.Fatal(err)
		}
		missing(t, o, c.name, c.sentinels, c.commands)
	}
	if _, err := os.Stat(filepath.Join(o.Layout.Root, "briefings")); !os.IsNotExist(err) {
		t.Errorf("a failed run wrote a page: %v", err)
	}
}

// missing checks that Run fails with one line naming every command to run.
func missing(t *testing.T, o Options, name string, sentinels []error, commands []string) {
	t.Helper()
	_, err := Run(o)
	for _, s := range sentinels {
		if !errors.Is(err, s) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, c := range commands {
		if err == nil || !strings.Contains(err.Error(), c) || strings.Contains(err.Error(), "\n") {
			t.Errorf("%s: want one line naming %q, got %v", name, c, err)
		}
	}
}

func TestOutOfDate(t *testing.T) {
	o := fixture(t)
	age(t, filepath.Join(o.Layout.State, salary.ResultDir, testSlug+".json"), 2)
	res, page := brief(t, o)
	contains(t, page, "**Out of date:** the posting changed after salary ran. Run `caddie salary "+testSlug+"` again.")
	age(t, filepath.Join(o.Layout.State, fit.Dir, testSlug+".json"), 2)
	res2, page := brief(t, o)
	contains(t, page, "after fit and salary ran. Run `caddie fit "+testSlug+" --table -` and `caddie salary ")
	if !reflect.DeepEqual(res.OutOfDate, []string{"salary"}) || !reflect.DeepEqual(res2.OutOfDate, []string{"fit", "salary"}) {
		t.Errorf("%v %v", res.OutOfDate, res2.OutOfDate)
	}
}

// Without findings the page says so and names the command; it does not fail.
func TestNoFindings(t *testing.T) {
	o := fixture(t)
	if err := os.Remove(filepath.Join(o.Layout.Root, "findings", "globex-institute.md")); err != nil {
		t.Fatal(err)
	}
	o.Research = []string{"https://globex.example/reports"}
	_, page := brief(t, o)
	for _, kind := range []string{"funding", "stability", "news"} {
		contains(t, page, "not researched yet: `caddie finding add globex-institute --kind "+kind+" --source <url>")
	}
	if n := strings.Count(page, "Start at <https://globex.example/reports>"); n != 1 {
		t.Errorf("research page named %d times:\n%s", n, page)
	}
	o.Company = ""
	_, page = brief(t, o)
	contains(t, page, "- Employer: the company name gives no findings file.")
}
