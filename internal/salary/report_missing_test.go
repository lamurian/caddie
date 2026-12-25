package salary

import (
	"slices"
	"testing"
)

// A scale that is known and not downloaded is a listed gap that says how to
// get it, never an error and never a figure.
func TestBuildScaleNotDownloaded(t *testing.T) {
	cases := []struct {
		company, portal, grade string
		ids                    []string
	}{
		{"World Health Organization", "who", "P-4", []string{"un-common-system"}},
		{"Asian Development Bank", "adb", "TI1", []string{"asian-development-bank", "asian-development-bank-hq-local"}},
	}
	for _, c := range cases {
		r := build(t, Input{Posting: post("Analyst", c.company, c.portal, "", c.grade, ""), ScaleDir: t.TempDir()})
		var run, reasons []string
		for _, g := range r.Missing {
			if g.Kind == KindPayScale {
				run, reasons = append(run, g.Run), append(reasons, g.Reason)
			}
		}
		var wantRun, wantReasons []string
		for _, id := range c.ids {
			wantRun = append(wantRun, "caddie scales fetch "+id)
			wantReasons = append(wantReasons, "the official scale for this employer is known but not downloaded, "+
				"run `caddie scales fetch "+id+"`")
		}
		if !slices.Equal(run, wantRun) || !slices.Equal(reasons, wantReasons) || kinds(r) != "" {
			t.Errorf("%s: %+v", c.portal, r)
		}
	}
}

// Nothing is published by IsDB, so there is nothing to download.
func TestBuildUnavailableNeedsNoDownload(t *testing.T) {
	p := post("Specialist", "Islamic Development Bank", "isdb", "Jeddah", "P4", "")
	r := build(t, Input{Posting: p, ScaleDir: t.TempDir()})
	for _, g := range r.Missing {
		if g.Run != "" {
			t.Errorf("%+v", g)
		}
	}
	if reason(r, KindPayScale) == "" || r.Advice != noFigure {
		t.Errorf("%+v", r)
	}
}
