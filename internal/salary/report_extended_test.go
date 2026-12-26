package salary

import (
	"strings"
	"testing"
)

// worldBank is a fictional post in Washington at the World Bank.
func worldBank(t *testing.T, title, contract, grade string) Report {
	t.Helper()
	return build(t, Input{Posting: post(title, "World Bank Group", "worldbank", "Washington, DC, US",
		grade, contract)})
}

// Extended-term consultants are on the salary scale, which has no EC grades:
// there is no figure, and that is the reason.
func TestBuildExtendedTermConsultant(t *testing.T) {
	titles := []string{"E T Consultant - Program Cordinator", "ET Consultant", "ETC, Disaster Risk",
		"Extended Term Consultant", "ET Temporary", "E.T. Consultant", "Analyst (ETC)"}
	for _, title := range titles {
		r := worldBank(t, title, "1 year 0 months", "EC2")
		if got := reason(r, KindPayScale); !strings.Contains(got, `the published scale has no grade "EC2"`) {
			t.Errorf("%q: %s", title, got)
		}
		if got := reason(r, KindSurvey); strings.Contains(got, "consultancy") {
			t.Errorf("%q: survey: %s", title, got)
		}
		if r := worldBank(t, title, "", "GF"); len(r.Figures) != 1 {
			t.Errorf("%q at GF: %+v", title, r.Missing)
		}
	}
}

// A short-term or plain consultant stays excluded, and "etc." is a word.
func TestBuildOtherConsultantsStayExcluded(t *testing.T) {
	cases := [][2]string{
		{"STC Analyst", ""}, {"Short Term Consultant", ""}, {"ST Consultant", ""},
		{"Consultant", ""}, {"Consultant (health, education, etc.)", ""},
		{"E T Consultant", "Short Term Consultant"},
	}
	for _, c := range cases {
		r := worldBank(t, c[0], c[1], "GF")
		if got := reason(r, KindPayScale); len(r.Figures) != 0 || !strings.Contains(got, "excludes") {
			t.Errorf("%v: %d figures, %s", c, len(r.Figures), got)
		}
	}
	// Where no scale names extended-term posts, the short forms mean nothing.
	p := post("ETC Consultant", "United Nations", "un", "Vienna", "P-3", "")
	if r := build(t, Input{Posting: p}); !strings.Contains(reason(r, KindPayScale), "excludes consultancy") {
		t.Errorf("UN: %+v", r.Missing)
	}
}
