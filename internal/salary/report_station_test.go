package salary

import (
	"encoding/json"
	"strings"
	"testing"
)

const baseOnlyLabel = "net base only; the duty station's post adjustment is not known, so take-home pay is higher"

// whoPost is a fictional WHO post at grade P-5.
func whoPost(t *testing.T, location string) Report {
	t.Helper()
	return build(t, Input{Posting: post("Coordinator", "World Health Organization", "who", location, "P-5", "")})
}

// WHO writes "Country-City": 70,000 and 82,000 net base times
// 1 + multiplier/100, with hyphenated names kept whole.
func TestBuildCountryCityForm(t *testing.T) {
	cases := map[string]float64{
		"Philippines-Manila": 87500, "Switzerland-Geneva": 126000, "Congo-Brazzaville": 115500,
		"Egypt-Cairo": 73500, "Guinea-Bissau": 78400, "Guinea-Bissau-Bissau": 78400,
		"Timor-Leste": 85400, "Timor-Leste-Dili": 85400, "Côte d'Ivoire-Abidjan": 92400,
		"Haiti-Port-au-Prince": 99400, "Port-au-Prince": 99400, "France-Lyon": 106400,
		"Korea, Republic of-Seoul": 113400, "Democratic Republic of the Congo-Kinshasa": 101500,
		"South Sudan-Juba": 120400, "Georgia-Tbilisi": 71400, "Switzerland-Geneva; Switzerland-Geneva": 126000,
	}
	for place, low := range cases {
		f := whoPost(t, place).Figures[0]
		if f.Range.Low != low {
			t.Errorf("%q: low %v, want %v (%+v)", place, f.Range.Low, low, f.Scale.PostAdjustment)
		}
	}
	for place, country := range map[string]string{
		"Philippines-Manila": "PH", "Congo-Brazzaville": "CG", "Korea, Republic of-Seoul": "KR",
		"Guinea-Bissau-Bissau": "GW", "Egypt-Cairo, Jordan-Amman": "",
	} {
		if got := whoPost(t, place).Job.Country; got != country {
			t.Errorf("%q: country %q, want %q", place, got, country)
		}
	}
}

// A figure without the post adjustment says so, and how to supply it.
func TestBuildBaseOnlyIsLabelled(t *testing.T) {
	for _, place := range []string{"Atlantis", "China-Shanghai", "Atlanta, Georgia, USA", "Multiple locations", ""} {
		f := whoPost(t, place).Figures[0]
		out, err := json.Marshal(f)
		if err != nil {
			t.Fatal(err)
		}
		if s := string(out); f.Range.Low != 70000 || !strings.Contains(s, baseOnlyLabel) ||
			!strings.Contains(s, "caddie salary a-job --country") {
			t.Errorf("%q: %s", place, s)
		}
	}
}

// Several stations give no single total, but one range for each.
func TestBuildSeveralStations(t *testing.T) {
	for _, place := range []string{"Egypt-Cairo, Jordan-Amman", "Egypt-Cairo; Jordan-Amman"} {
		f := whoPost(t, place).Figures[0]
		notes := strings.Join(f.Notes, " ")
		for _, want := range []string{"several duty stations", "Egypt", "73500 to 86100", "Jordan", "80500"} {
			if !strings.Contains(notes, want) {
				t.Errorf("%q: notes lack %q: %s", place, want, notes)
			}
		}
		if f.Range.Low != 70000 || f.Scale.PostAdjustment.Known {
			t.Errorf("%q: %+v", place, f.Range)
		}
	}
	for _, place := range []string{"Egypt-Cairo; somewhere else", "Egypt-Cairo, somewhere else"} {
		if f := whoPost(t, place).Figures[0]; f.Range.Low != 70000 {
			t.Errorf("%q: one unknown place still gave a total: %v", place, f.Range)
		}
	}
}

// --country settles the post adjustment the location does not.
func TestBuildCountryGivesPostAdjustment(t *testing.T) {
	cases := []struct {
		location, country string
		low               float64
	}{
		{"Atlantis", "SS", 120400}, {"", "PH", 87500}, {"Egypt-Cairo, Jordan-Amman", "EG", 73500},
		{"Atlantis", "US", 70000}, {"Atlantis", "CN", 70000}, {"Switzerland-Geneva", "PH", 126000},
	}
	for _, c := range cases {
		p := post("Coordinator", "World Health Organization", "who", c.location, "P-5", "")
		f := build(t, Input{Posting: p, Country: c.country}).Figures[0]
		if f.Range.Low != c.low {
			t.Errorf("%q --country %s: low %v, want %v", c.location, c.country, f.Range.Low, c.low)
		}
	}
}

// A city alone is placed by the ICSC list of duty stations (P-3, 72%).
func TestBuildCityOnly(t *testing.T) {
	r := build(t, Input{Posting: post("Officer", "United Nations", "un", "Wau", "P-3", "")})
	f := r.Figures[0]
	if f.Range.Low != 86000 || f.Range.High != 106640 {
		t.Fatalf("got %+v %+v", f.Range, f.Scale.PostAdjustment)
	}
	notes := strings.Join(f.Notes, " ")
	if !strings.Contains(notes, "ICSC/CIRC/HC/99/Rev.1") || !strings.Contains(notes, "SOUTH SUDAN") {
		t.Errorf("notes %q", notes)
	}
	// A name in two countries of the list is not guessed.
	for _, place := range []string{"Tripoli", "Hyderabad", "Wau, Sudan"} {
		r := build(t, Input{Posting: post("Officer", "United Nations", "un", place, "P-3", "")})
		if place != "Wau, Sudan" && r.Figures[0].Range.Low != 50000 {
			t.Errorf("%q: %+v", place, r.Figures[0].Range)
		}
	}
}
