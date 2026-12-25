package source

import (
	"reflect"
	"testing"
)

// Every shipped portal lists its official pages (ADR 0034), except where the
// terms forbid automated collection.
func TestEveryPortalListsResearch(t *testing.T) {
	portals, err := LoadAllPortals("../../portals")
	if err != nil {
		t.Fatal(err)
	}
	if len(portals) == 0 {
		t.Fatal("no portals loaded")
	}
	for _, p := range portals {
		n := len(p.Research)
		if p.NoFetch && n != 0 {
			t.Errorf("%s: no_fetch portal lists %d research pages", p.Org, n)
		}
		if !p.NoFetch && (n < 2 || n > 4) {
			t.Errorf("%s: %d research pages, want 2 to 4", p.Org, n)
		}
	}
	if got := NoFetchDomains(portals); !reflect.DeepEqual(got, []string{"mckinsey.com"}) {
		t.Errorf("no_fetch domains: got %q", got)
	}
}
