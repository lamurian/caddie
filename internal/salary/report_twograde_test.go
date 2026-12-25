package salary

import (
	"strings"
	"testing"
)

const adbHQ = "Asian Development Bank Headquarters, Manila, Philippines"

// Two grades give a labelled figure each, never one range over both.
func TestBuildTwoGrades(t *testing.T) {
	cases := []struct {
		company, portal, location, grade string
		want                             [2]string
		low, high                        [2]float64
	}{
		{"Asian Development Bank", "adb", adbHQ, "TI1/TI2", [2]string{"TI1", "TI2"},
			[2]float64{100000, 110000}, [2]float64{140000, 150000}},
		{"Asian Development Bank", "adb", adbHQ, "TI 1/2", [2]string{"TI1", "TI2"},
			[2]float64{100000, 110000}, [2]float64{140000, 150000}},
		{"United Nations", "un", "Atlantis", "P-3/P-4", [2]string{"P-3", "P-4"},
			[2]float64{50000, 60000}, [2]float64{62000, 72000}},
	}
	for _, c := range cases {
		r := build(t, Input{Posting: post("Specialist", c.company, c.portal, c.location, c.grade, "")})
		if kinds(r) != "pay_scale pay_scale" || r.Job.Grade != c.grade {
			t.Errorf("%s: figures %q, missing %+v", c.grade, kinds(r), r.Missing)
			continue
		}
		for i, f := range r.Figures {
			if f.Grade != c.want[i] || f.Scale.Grade != c.want[i] || f.Range.Low != c.low[i] ||
				f.Range.High != c.high[i] || !strings.HasPrefix(f.Range.Of, "grade "+c.want[i]+", ") {
				t.Errorf("%s figure %d: grade %q, range %+v", c.grade, i, f.Grade, f.Range)
			}
		}
	}
}

// One grade carries no label; a grade a scale lacks is a gap of its own, and
// a refusal both grades share is reported once.
func TestBuildTwoGradeGaps(t *testing.T) {
	adb := func(grade, contract string) Report {
		return build(t, Input{Posting: post("Specialist", "Asian Development Bank", "adb", adbHQ, grade, contract)})
	}
	if r := adb("TI1", ""); r.Figures[0].Grade != "" {
		t.Errorf("one grade is labelled %q", r.Figures[0].Grade)
	}
	r := adb("TI4/TI9", "")
	if kinds(r) != "pay_scale" || r.Figures[0].Grade != "TI4" || !strings.Contains(reason(r, KindPayScale), `"TI9"`) {
		t.Errorf("figures %q, gaps %q", kinds(r), reason(r, KindPayScale))
	}
	r = adb("TI1/TI2", "Consultancy")
	if got := reason(r, KindPayScale); kinds(r) != "" || strings.Contains(got, " | ") {
		t.Errorf("figures %q, gaps %q", kinds(r), got)
	}
}

// The contract words `posting save` stores for each organisation's job page
// (the values of internal/posting/pages_test.go) keep the post on its scale.
func TestBuildStoredContractWords(t *testing.T) {
	cases := []struct{ company, portal, location, grade, contract, figures string }{
		{"Asian Development Bank", "adb", adbHQ, "TI1/TI2", "fixed term appointment", "pay_scale pay_scale"},
		{"World Health Organization", "who", "Switzerland-Geneva", "P-4", "Fixed-term appointment", "pay_scale"},
		// A UN temporary appointment is paid on the common scale.
		{"United Nations", "un", "NAIROBI", "P-3", "Temporary Opportunities", "pay_scale"},
		{"World Bank Group", "worldbank", "Washington, DC, US", "GF", "3 years 0 months", "pay_scale"},
		// IsDB publishes no scale: a gap, not an exclusion.
		{"Islamic Development Bank", "isdb", "Dakar, Senegal", "E3", "Fixed Term", ""},
	}
	for _, c := range cases {
		r := build(t, Input{Posting: post("Analyst", c.company, c.portal, c.location, c.grade, c.contract)})
		gaps := reason(r, KindPayScale)
		if kinds(r) != c.figures || strings.Contains(gaps, "excludes") {
			t.Errorf("%s %q: figures %q, gaps %q", c.portal, c.contract, kinds(r), gaps)
		}
		if c.portal == "isdb" && !strings.Contains(gaps, "no pay scale is published") {
			t.Errorf("isdb gaps %q", gaps)
		}
	}
}

// The same kind of word can put a post outside a scale.
func TestBuildContractWordsThatExclude(t *testing.T) {
	cases := []struct{ company, portal, location, grade, contract, want string }{
		{"Asian Development Bank", "adb", adbHQ, "TI1", "Temporary appointment", "excludes temporary"},
		{"United Nations", "un", "NAIROBI", "P-3", "Consultants", "excludes consultancy"},
		{"United Nations", "un", "NAIROBI", "P-3", "Individual Contractors", "excludes individual-contractor"},
		{"United Nations", "un", "NAIROBI", "P-3", "Internships", "excludes internship"},
		{"World Bank Group", "worldbank", "Washington, DC, US", "GF", "Short Term Consultant",
			`excludes "Short Term Consultant"`},
	}
	for _, c := range cases {
		r := build(t, Input{Posting: post("Analyst", c.company, c.portal, c.location, c.grade, c.contract)})
		if got := reason(r, KindPayScale); kinds(r) != "" || !strings.Contains(got, c.want) {
			t.Errorf("%s %q: figures %q, gaps %q", c.portal, c.contract, kinds(r), got)
		}
	}
}
