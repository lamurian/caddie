package briefing

import (
	"context"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/config"
	"github.com/lamurian/caddie/internal/salary"
	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

// saveTwoGradePay saves what `caddie salary` answers for an ADB posting of
// two grades, on the shipped portals and scales.
func saveTwoGradePay(t *testing.T, o Options, stated int) {
	t.Helper()
	portals, err := source.LoadAllPortals("../../portals")
	if err != nil {
		t.Fatal(err)
	}
	report, err := salary.Build(context.Background(), salary.Input{Today: today,
		ScaleDir: testScales, RecipeDir: testRecipes, Portals: portals, Client: offline{},
		Posting: workspace.Posting{Slug: o.Slug, Title: "Specialist", Company: "Asian Development Bank",
			Source: "portal:adb", Location: "Manila, Philippines", Grade: "TI1/TI2", SalaryMin: stated}})
	if err != nil {
		t.Fatal(err)
	}
	if err := salary.Save(o.Layout.State, report); err != nil {
		t.Fatal(err)
	}
}

// Both grades are on the page, each labelled and compared on its own.
func TestBriefTwoGrades(t *testing.T) {
	o := fixture(t)
	o.Preferences.Salary = config.Salary{Currency: "USD", Period: "year", Minimum: 105000, Target: 110000}
	saveTwoGradePay(t, o, 0)
	_, page := brief(t, o)
	contains(t, page,
		"- Pay, grade TI1: **USD 100,000 to 140,000 per year, net**.",
		"- Also, grade TI2: USD 110,000 to 150,000 per year, net",
		"(USD per year): grade TI1, it starts below your minimum and reaches your target; "+
			"grade TI2, all of it reaches your target.")
	if n := strings.Count(page, "\n"); n > 60 {
		t.Errorf("%d lines", n)
	}
	if strings.Contains(page, "100,000 to 150,000") {
		t.Error("the grades were blended into one range")
	}
}

// A pay the posting states is quoted first; both grades still follow it.
func TestBriefTwoGradesAfterStatedPay(t *testing.T) {
	o := fixture(t)
	saveTwoGradePay(t, o, 120000)
	_, page := brief(t, o)
	contains(t, page, "- Also, grade TI1: USD 100,000", "- Also, grade TI2: USD 110,000")
}

// The page of two grades stays one page however large the inputs.
func TestOversizedPageTwoGrades(t *testing.T) {
	in := oversized()
	in.Preferences.Salary = config.Salary{Currency: "USD", Period: "year", Minimum: 90000, Target: 100000}
	for i := range in.pay.Figures {
		in.pay.Figures[i].Grade = []string{"TI1", "TI2"}[i%2]
	}
	page := render(in, decide(in), nil)
	if n := strings.Count(page, "\n"); n > 60 {
		t.Errorf("%d lines:\n%s", n, page)
	}
	contains(t, page, "- Pay, grade TI1:", "- Also, grade TI2:")
}
