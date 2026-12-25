package briefing

import (
	"context"
	"testing"

	"github.com/lamurian/caddie/internal/salary"
	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

// A scale that is not downloaded is named on the page with its command,
// whether or not another source gave a figure.
func TestBriefScaleNotDownloaded(t *testing.T) {
	portals, err := source.LoadAllPortals("../../portals")
	if err != nil {
		t.Fatal(err)
	}
	for _, stated := range []int{0, 90000} {
		o := fixture(t)
		report, err := salary.Build(context.Background(), salary.Input{Today: today,
			ScaleDir: t.TempDir(), RecipeDir: testRecipes, Portals: portals, Client: offline{},
			Posting: workspace.Posting{Slug: o.Slug, Title: "Specialist", Company: "Asian Development Bank",
				Source: "portal:adb", Location: "Manila", Grade: "TI1", SalaryMin: stated}})
		if err != nil {
			t.Fatal(err)
		}
		if err := salary.Save(o.Layout.State, report); err != nil {
			t.Fatal(err)
		}
		_, page := brief(t, o)
		for _, id := range []string{"asian-development-bank", "asian-development-bank-hq-local"} {
			contains(t, page, "the official scale for this employer is known but not downloaded, "+
				"run `caddie scales fetch "+id+"`.")
		}
	}
}
