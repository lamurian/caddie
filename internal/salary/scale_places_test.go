package salary

import "testing"

// A country of the list of duty stations resolves to one post adjustment,
// and to none where the table has several entries for it or none. The names
// and figures are those of the fictional download.
func TestDutyStationCountries(t *testing.T) {
	s := loadUN(t)
	pa := s.PostAdjustment
	idx, err := pa.index()
	if err != nil {
		t.Fatal(err)
	}
	if n := len(pa.dutyStations.Countries); n != 150 {
		t.Errorf("countries = %d", n)
	}
	cases := map[string]bool{
		"HAITI": true, "INDIA": true, "KOREA, REPUBLIC OF": true, "SOUTH SUDAN": true,
		"PAKISTAN": false, "France": false, "Switzerland": true, "TESTLAND 008": false,
	}
	for country, want := range cases {
		if _, ok := entryOf(idx, pa.Stations, country); ok != want {
			t.Errorf("%q: resolved = %v", country, ok)
		}
	}
}
