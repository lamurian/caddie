package source

import "testing"

// Every shipped portal lists its official pages (ADR 0034).
func TestEveryPortalListsResearch(t *testing.T) {
	portals, err := LoadAllPortals("../../portals")
	if err != nil {
		t.Fatal(err)
	}
	if len(portals) == 0 {
		t.Fatal("no portals loaded")
	}
	for _, p := range portals {
		if n := len(p.Research); n < 2 || n > 4 {
			t.Errorf("%s: %d research pages, want 2 to 4", p.Org, n)
		}
	}
}
