package briefing

import (
	"context"
	"testing"

	"github.com/lamurian/caddie/internal/config"
	"github.com/lamurian/caddie/internal/salary"
	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

// A pay scale figure without the post adjustment says so on the pay line,
// with the command that supplies it.
func TestBriefBaseOnly(t *testing.T) {
	o := fixture(t)
	o.Preferences.Salary = config.Salary{Currency: "USD", Period: "year", Minimum: 150000, Target: 160000}
	portals, err := source.LoadAllPortals("../../portals")
	if err != nil {
		t.Fatal(err)
	}
	report, err := salary.Build(context.Background(), salary.Input{Today: today,
		ScaleDir: testScales, RecipeDir: testRecipes, Portals: portals, Client: offline{},
		Posting: workspace.Posting{Slug: o.Slug, Title: "Officer", Company: "United Nations",
			Source: "portal:un", Location: "Atlantis", Grade: "P-3"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := salary.Save(o.Layout.State, report); err != nil {
		t.Fatal(err)
	}
	_, page := brief(t, o)
	contains(t, page,
		"- Pay: **USD 50,000 to 62,000 per year, net**. **Net base only; the duty station's post adjustment "+
			"is not known, so take-home pay is higher.** Run `caddie salary "+testSlug+" --country <cc>`.",
		"all of it is below your minimum (net base only, take-home is higher)")
}
