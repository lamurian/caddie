package similar

import (
	"testing"

	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

func seedOf(title, location, requirements string) Seed {
	p := workspace.Posting{Title: title, Company: "Example Health Organization", Location: location}
	return newSeed(p, []byte("---\nslug: s\n---\n\n## Requirements\n\n"+requirements))
}

// Each component is scored on its own; only a shared subject, a skill in
// the title or a role at the same grade makes a job similar.
func TestScore(t *testing.T) {
	seed := seedOf("Data Officer (P-3)", "Geneva, Switzerland", "- Python\n- epidemiology\n")
	cases := []struct {
		title, location, text string
		points                Points
		related               bool
	}{
		{"Data Officer, P3", "Switzerland-Geneva", "Python and epidemiology", Points{50, 10, 15, 10}, true},
		{"Data Officer (P-4)", "Bern, Switzerland", "", Points{50, 0, 8, 5}, true},
		{"Finance Officer (P 3)", "", "", Points{12, 0, 15, 0}, true}, // the same grade
		{"Finance Officer", "", "Python", Points{12, 5, 0, 0}, false}, // a skill in "about us" only
		{"Python Developer", "", "", Points{0, 5, 0, 0}, true},
		{"Head of the Senior Office", "Geneva, Switzerland", "", Points{0, 0, 0, 10}, false},
	}
	for _, c := range cases {
		j := source.Job{Title: c.title, Location: c.location}
		grade := gradeOf(c.title, "")
		p, m := seed.score(j, grade, c.text)
		if p != c.points || seed.related(c.title, grade, m) != c.related {
			t.Errorf("%q: %+v related %v, want %+v %v", c.title, p, !c.related, c.points, c.related)
		}
	}
}

func TestLevelAndRemote(t *testing.T) {
	seed := seedOf("Senior Biostatistician", "Remote (EU)", "")
	p, _ := seed.score(source.Job{Title: "Sr. Biostatistician", WorkMode: "wfh"}, "", "")
	if want := (Points{Title: 50, Grade: 10, Location: 5}); p != want {
		t.Errorf("got %+v, want %+v", p, want)
	}
}

// A seed of role words only still finds its like.
func TestRelatedRoleOnlyTitle(t *testing.T) {
	seed := seedOf("Programme Officer", "", "")
	_, m := seed.score(source.Job{Title: "Project Officer"}, "", "")
	if !seed.related("Project Officer", "", m) {
		t.Error("officer is all there is to match")
	}
}

// The placeholder of an empty section is not a skill.
func TestSeedIgnoresPlaceholder(t *testing.T) {
	l := testLayout(t)
	writeSeed(t, l, "---\nslug: seed\ntitle: Analyst\nstatus: saved\n---\n\n## Requirements\n\n"+
		"_Not stated in the posting._\n")
	seed, err := ReadSeed(l, "seed")
	if err != nil || len(seed.Skills) != 0 {
		t.Errorf("skills %q, %v", seed.Skills, err)
	}
}
