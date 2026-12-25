package salary

import "testing"

func TestCountryAndCity(t *testing.T) {
	cases := []struct{ location, country, city string }{
		{"Amsterdam, NL", "NL", "Amsterdam"},
		{"Geneva, Switzerland", "CH", "Geneva"},
		{"Washington, DC, United States", "US", "Washington"},
		{"London, UK", "GB", "London"},
		{"Manila - Philippines", "PH", "Manila"},
		{"The Netherlands", "NL", ""},
		{"DE", "", ""},
		{"Berlin, DE", "", "Berlin"}, // Delaware or Germany
		{"Atlanta, Georgia", "", "Atlanta"},
		{"Berlin, Germany; Paris, France", "", ""},
		{"Remote", "", ""},
		{"GENEVA", "", "GENEVA"},
		{"", "", ""},
	}
	for _, c := range cases {
		if country, city := countryOf(c.location), cityOf(c.location); country != c.country || city != c.city {
			t.Errorf("%q: country %q city %q, want %q %q", c.location, country, city, c.country, c.city)
		}
	}
}

func TestOccupationAndSearchTitle(t *testing.T) {
	cases := []struct{ title, group, search string }{
		{"Senior Data Scientist", "2", "Senior Data Scientist"},
		{"Engineering Manager (m/f/d)", "1", "Engineering Manager"},
		{"Head of Data Science", "1", "Head of Data Science"},
		{"Lab Technician", "3", "Lab Technician"},
		{"Payroll Clerk", "4", "Payroll Clerk"},
		{"Economist / 260862", "2", "Economist"},
		{"Specialist [remote] - Health", "", "Specialist"},
		{"Internal Auditor", "", "Internal Auditor"},
	}
	for _, c := range cases {
		if group, search := iscoOf(c.title), searchTitle(c.title); group != c.group || search != c.search {
			t.Errorf("%q: group %q search %q", c.title, group, search)
		}
	}
}
