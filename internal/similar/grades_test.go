package similar

import (
	"reflect"
	"testing"

	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

// A posting of two grades matches a job of either, and the grade next to
// either is one step away.
func TestScoreTwoGrades(t *testing.T) {
	seed := seedOf("Data Officer (P3/P4)", "Geneva", "")
	if seed.Grade != "P-3/P-4" {
		t.Fatalf("seed grade %q", seed.Grade)
	}
	for title, want := range map[string]int{
		"Data Officer (P-3)": sameGrade, "Data Officer, P4": sameGrade, "Data Officer (P-4/P-5)": sameGrade,
		"Data Officer (P-5)": nextGrade, "Data Officer (P-2)": nextGrade, "Data Officer (P-1)": 0,
		"Data Officer": 0,
	} {
		grade := gradeOf(title, "")
		p, m := seed.score(source.Job{Title: title}, grade, "")
		if p.Grade != want || p.Title != titleMax || !seed.related(title, grade, m) {
			t.Errorf("%q: %+v, want grade points %d", title, p, want)
		}
	}
	// A shared role word alone needs the same grade: either one.
	role := seedOf("Data Officer (P3/P4)", "", "")
	for title, want := range map[string]bool{"Finance Officer, P4": true, "Finance Officer, P5": false} {
		grade := gradeOf(title, "")
		if _, m := role.score(source.Job{Title: title}, grade, ""); role.related(title, grade, m) != want {
			t.Errorf("%q related %v", title, !want)
		}
	}
}

// Grades a title cannot show, as ADB's, are matched from the stated field.
func TestStatedTwoGrades(t *testing.T) {
	seed := newSeed(workspace.Posting{Title: "Gender Specialist", Grade: "TI1/TI2"}, nil)
	for stated, want := range map[string]int{"TI1": sameGrade, "TI2": sameGrade, "TI3": 0} {
		p, _ := seed.score(source.Job{Title: "Gender Specialist"}, gradeOf("Gender Specialist", stated), "")
		if p.Grade != want {
			t.Errorf("%q: %d, want %d", stated, p.Grade, want)
		}
	}
	if got := gradeParts("NO-B/C"); !reflect.DeepEqual(got, []string{"NO-B", "NO-C"}) {
		t.Errorf("gradeParts = %v", got)
	}
}

// A job page's grade counts when its listing and title state none.
func TestRunReadsThePagesGrade(t *testing.T) {
	w := &web{pages: map[string]string{
		ownListing:   portalFeed(entry{"2", "Data Officer", "Geneva", "2026-11-30", ""}),
		ownJob + "2": "<main><p>Grade: P4</p><p>A fictional post in a fictional team.</p></main>",
		boardList:    boardFeed(),
	}}
	o := options(t, w)
	writeSeed(t, o.Layout, "---\nslug: seed\ntitle: Data Officer\ncompany: Example Health Organization\n"+
		"grade: P-3/P-4\nurl: "+ownJob+"1\nsource: portal:example\nstatus: saved\n---\n")
	res := run(t, o)
	if len(res.Results) != 1 || res.Results[0].Grade != "P-4" || res.Results[0].Points.Grade != sameGrade {
		t.Errorf("results = %+v", res.Results)
	}
}
