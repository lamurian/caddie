package finding

import "testing"

func TestQuoteMatching(t *testing.T) {
	const text = "We’ll keep “core” posts – about 1,500 — through the 2027–28 budget, up by 5.5 percent."
	cases := map[string]bool{
		`We'll keep "core" posts - about 1,500`:       true,
		"WE'LL   keep\n&quot;core&quot; posts":        true,
		"through the 2027-28 budget, up":              true,
		"keep core posts about 1,500":                 false,
		"posts - about 1,50":                          false,
		"posts - about 1":                             false,
		"budget, up by 5":                             false,
		"5 percent":                                   false,
		"e'll keep \"core\" posts - about":            false,
		"through the 2027-28 budget, up by 5.5 perce": false,
	}
	for q, want := range cases {
		if got := contains(normalise(text), normaliseQuote(q)); got != want {
			t.Errorf("%q: got %v, want %v", q, got, want)
		}
	}
}
