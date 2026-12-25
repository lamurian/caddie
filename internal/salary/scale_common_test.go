package salary

import "testing"

// loadUN is the fictional fetched scale with the recipe's aliases.
func loadUN(t *testing.T) *Scale {
	t.Helper()
	s, err := Load(testScales, "un-common-system")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// The aliases of the recipe place the cities postings name. The multipliers
// are fictional.
func TestUNStations(t *testing.T) {
	s := loadUN(t)
	cases := map[string]float64{
		"Geneva, Switzerland": 80, "New York, USA": 70, "Vienna": 40,
		"Copenhagen, Denmark": 60, "Nairobi (Kenya)": 35, "Bangkok": 30,
		"Rome, Italy": 20, "Paris, France": 50, "Washington, D.C.": 55,
		"Goma, Congo, Dem. Rep.": 45, "Manila": 25, "Amman": 15,
	}
	for place, want := range cases {
		name, ok := s.PostAdjustment.station(place)
		if !ok || s.PostAdjustment.Stations[name] != want {
			t.Errorf("%q matched %q (%v), want %v", place, name, ok, want)
		}
	}
	for _, place := range []string{"France", "Atlanta, Georgia, USA", "Shanghai, China", "Remote"} {
		if name, ok := s.PostAdjustment.station(place); ok {
			t.Errorf("%q matched %q, want unknown", place, name)
		}
	}
}

func TestUNExcludesNonStaff(t *testing.T) {
	s := loadUN(t)
	for _, kind := range []string{"consultancy", "Individual contractor", "Internship", "volunteer", "General Service"} {
		if !s.Excluded(kind) {
			t.Errorf("%q is not excluded", kind)
		}
	}
}
