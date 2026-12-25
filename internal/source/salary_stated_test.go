package source

import (
	"slices"
	"testing"
)

func TestStatedSalaries(t *testing.T) {
	year := func(min, max int, cur string) []Salary { return []Salary{{min, max, cur, "year"}} }
	for text, want := range map[string][]Salary{
		"Salary: EUR 60,000 - 70,000 per year":          year(60000, 70000, "EUR"),
		"The annual salary is US$ 80,100.":              year(80100, 80100, "USD"),
		"Salary range: 55 000 to 65 000 CHF":            year(55000, 65000, "CHF"),
		"Compensation\n£50k – £60k":                     year(50000, 60000, "GBP"),
		"Monthly salary: DKK 40,000":                    {{40000, 40000, "DKK", "month"}},
		"Salary: $30 per hour":                          {{30, 30, "USD", "hour"}},
		"Salary of EUR 60,000. Also salary EUR 60,000.": year(60000, 60000, "EUR"),
		"P-3 salary USD 70,000\nP-4 salary USD 90,000": {
			{70000, 70000, "USD", "year"}, {90000, 90000, "USD", "year"}},
		"Salary scale 2026: grade 5":                      nil,
		"We manage a budget of EUR 5,000,000 in salary":   nil,
		"Relocation allowance on top of salary: USD 3000": nil,
		"Founded in 2019, we have 4,000 staff":            nil,
		"Salary: 60,000":                                  nil, // no currency
		"Salary: EUR 500":                                 nil, // no period
		"EUR 60,000":                                      nil, // not about salary
	} {
		if got := StatedSalaries(text); !slices.Equal(got, want) {
			t.Errorf("%q: got %+v, want %+v", text, got, want)
		}
	}
}
