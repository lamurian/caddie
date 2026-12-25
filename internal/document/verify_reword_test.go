package document

import (
	"reflect"
	"testing"
)

const (
	histLead   = "Lead the statistical analysis plan for three multi-centre trials"
	histPipe   = "Built a survival analysis pipeline in R that cut reporting time from two weeks to two days"
	histMentor = "Mentor two junior analysts"
	inflated   = "Single-handedly led and won approval for three multi-centre trials"
)

// Inflated, shortened and added bullets are listed beside the closest
// history bullet of the same entry, and the draft still passes.
func TestVerifyRewordedFixture(t *testing.T) {
	r := Verify(readDraft(t, "resume-inflated.md"), Sources{Profile: testProfile(t)})
	want := []Rewording{
		{7, inflated, histLead},
		{10, "Mentor two analysts", histMentor},
		{25, "Graduated with distinction", ""},
	}
	if !r.OK() || !reflect.DeepEqual(r.Reworded, want) {
		t.Errorf("OK %v, untraceable %+v\n got %+v\nwant %+v", r.OK(), r.Untraceable, r.Reworded, want)
	}
}

func TestVerifyRewordedCases(t *testing.T) {
	const job = "### Senior Biostatistician\nFjordline Health Research\nMar 2023 – Present\n"
	p := testProfile(t)
	cases := []struct {
		name, doc string
		want      []Rewording
	}{
		{"verbatim", job + "- " + histLead + "\n- " + histMentor, []Rewording{}},
		{"case, spacing, emphasis, end punctuation",
			job + "1. _mentor_   **two** `junior` Analysts!", []Rewording{}},
		{"wrapped lazily and after a blank line",
			job + "- Mentor two\njunior analysts\n- Mentor two\n\n  junior analysts\\", []Rewording{}},
		{"wrapped and changed", job + "- Mentor two\n  senior analysts",
			[]Rewording{{4, "Mentor two senior analysts", histMentor}}},
		{"cut short", job + "- Built a survival analysis pipeline in R",
			[]Rewording{{4, "Built a survival analysis pipeline in R", histPipe}}},
		{"borrowed from another entry", job + "- Automated weekly dashboards with Python",
			[]Rewording{{4, "Automated weekly dashboards with Python", histLead}}},
		{"under a sub-heading", job + "#### Highlights\n- Mentor junior analysts",
			[]Rewording{{5, "Mentor junior analysts", histMentor}}},
		{"skills and unmatched entries are out of scope",
			"### Head of Data\n- Ran it\n\n" + job + "\n## Skills\n- Survival analysis", []Rewording{}},
		{"paragraph after the list is not a bullet",
			job + "- " + histMentor + "\n\nOpen to travel.", []Rewording{}},
	}
	for _, c := range cases {
		r := Verify([]byte(c.doc), Sources{Profile: p})
		if !reflect.DeepEqual(r.Reworded, c.want) {
			t.Errorf("%s: got %+v, want %+v", c.name, r.Reworded, c.want)
		}
	}
}

// A draft that states nothing checkable does not pass.
func TestVerifyNoClaims(t *testing.T) {
	p := testProfile(t)
	for name, doc := range map[string][]byte{
		"empty":         nil,
		"blank":         []byte(" \n\n"),
		"headings only": []byte("## About\n\n## Skills\n"),
		"opinion":       readDraft(t, "cover-letter-opinion-only.md"),
	} {
		r := Verify(doc, Sources{Profile: p, Targets: verifyTargets})
		if r.OK() || r.Claims != 0 || len(r.Untraceable) != 0 || r.Reworded == nil {
			t.Errorf("%s: OK %v, %+v", name, r.OK(), r)
		}
	}
}
