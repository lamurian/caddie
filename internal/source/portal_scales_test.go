package source

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

// Every scale a shipped portal names has a recipe, and the organisations with
// a recipe name it.
func TestPortalPayScales(t *testing.T) {
	portals, err := LoadAllPortals("../../portals")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, p := range portals {
		for _, name := range p.PayScales {
			if _, err := os.Stat("../../pay-scales/sources/" + name + ".yml"); err != nil {
				t.Errorf("%s: %v", p.Org, err)
			}
		}
		if len(p.PayScales) > 0 {
			got[p.Org] = strings.Join(p.PayScales, " ")
		}
	}
	want := map[string]string{
		"un": "un-common-system", "who": "un-common-system", "worldbank": "world-bank-group",
		"adb":  "asian-development-bank asian-development-bank-hq-local",
		"isdb": "islamic-development-bank",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestPortalPayScaleNames(t *testing.T) {
	p := Portal{PayScales: []string{"../secret"}}
	if pr := p.checkPayScales(); pr == nil || pr.field != "pay_scales" {
		t.Errorf("got %+v", pr)
	}
}
