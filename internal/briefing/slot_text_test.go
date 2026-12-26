package briefing

import (
	"slices"
	"strings"
	"testing"
)

// filled is page with text in the leverage slot.
func filled(page, text string) string {
	return strings.Replace(page, "<!-- slot:leverage -->(not written yet)",
		"<!-- slot:leverage -->"+text, 1)
}

func TestSlotTextIsKept(t *testing.T) {
	o := fixture(t)
	_, page := brief(t, o)
	// Numbers the inputs state, however written; a date gives its parts.
	text := "Ask for 82k, not 68,000.00; reply by 14 November 2026. Cite the 4 percent."
	text = strings.Replace(text, "November ", "", 1)
	edited := filled(page, text)
	put(t, o.Layout.Root+"/briefings/"+testSlug+".md", []byte(edited))
	res, again := brief(t, o)
	if again != edited {
		t.Errorf("not kept:\n%s", again)
	}
	if !slices.Equal(res.EmptySlots, []string{"career", "documents", "contact"}) {
		t.Errorf("empty slots %v", res.EmptySlots)
	}
	_, third := brief(t, o)
	if third != edited {
		t.Errorf("a third run changed the page:\n%s", third)
	}
}

func TestSlotRefused(t *testing.T) {
	o := fixture(t)
	_, page := brief(t, o)
	cases := map[string]string{
		filled(page, "Ask for 95000."):                            "it states 95000, a number no input holds",
		filled(page, "Ask for 90k."):                              "it states 90000",
		filled(page, "Closes 2026-12-01."):                        "it states 2026-12-01",
		filled(page, "Two lines:\n## Verdict"):                    "it must be one line",
		filled(page, strings.Repeat("word ", 40)):                 "over 160 characters",
		filled(page, "hidden <!-- note -->"):                      "must not hold a comment",
		strings.Replace(page, "<!-- /slot:career -->", "", 1):     "missing or broken",
		page + "<!-- slot:leverage -->x<!-- /slot:leverage -->\n": "missing or broken",
		page + "<!-- slot:salary -->x<!-- /slot:salary -->\n":     "a slot marker that caddie did not write",
		"My own notes.\n":                                         "missing or broken",
	}
	for edited, why := range cases {
		refused(t, o, edited, why)
	}
}

// The user's own figures may be quoted even when the page does not show them.
func TestSlotOwnFigures(t *testing.T) {
	o := fixture(t)
	o.Preferences.Salary.Currency = "USD" // so the page compares nothing
	o.Preferences.Family.MaxTravelPercent = 35
	_, page := brief(t, o)
	edited := filled(page, "Say you need 70,000 and travel at most 35 percent.")
	put(t, o.Layout.Root+"/briefings/"+testSlug+".md", []byte(edited))
	if _, again := brief(t, o); again != edited {
		t.Errorf("not kept:\n%s", again)
	}
}

func TestNumbers(t *testing.T) {
	got := numbers("P-3 pays 50,000 or 90k; 1.2M in 2026-11-14, 4.50% and 23.5 an hour")
	want := []string{"3", "50000", "90000", "1200000", "2026-11-14", "4.5", "23.5"}
	if !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
}
