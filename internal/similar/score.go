package similar

import (
	"slices"
	"strings"

	"github.com/lamurian/caddie/internal/source"
)

// The most each component gives, in points.
const (
	titleMax       = 50
	skillPoints    = 5 // per requirement keyword found
	skillsMax      = 25
	sameGrade      = 15
	nextGrade      = 8
	sameLevel      = 10
	samePlace      = 10
	nearPlace      = 5
	specificWeight = 3 // a title word that says what the job is about
)

// Points is the score per component.
type Points struct {
	Title    int `json:"title"`
	Skills   int `json:"skills"`
	Grade    int `json:"grade_or_level"`
	Location int `json:"location"`
}

func (p Points) total() int { return p.Title + p.Skills + p.Grade + p.Location }

// Matched names what earned the title and skill points.
type Matched struct {
	Title  []string `json:"title"`
	Skills []string `json:"skills"`
}

func weight(w string) int {
	if generic[w] {
		return 1
	}
	return specificWeight
}

func weightOf(ws []string) int {
	n := 0
	for _, w := range ws {
		n += weight(w)
	}
	return n
}

// score compares one job with the seed. text is what else is known about the
// job (summary or page), read for skills only.
func (s Seed) score(j source.Job, grade, text string) (Points, Matched) {
	mine, theirs := titleWords(s.Title, s.Grade), titleWords(j.Title, grade)
	m := Matched{Title: []string{}, Skills: s.skillsIn(j.Title + "\n" + text)}
	for _, w := range mine {
		if slices.Contains(theirs, w) {
			m.Title = append(m.Title, w)
		}
	}
	p := Points{Skills: min(len(m.Skills)*skillPoints, skillsMax),
		Grade: s.gradePoints(j.Title, grade), Location: s.placePoints(j)}
	if len(m.Title) > 0 {
		p.Title = titleMax * 2 * weightOf(m.Title) / (weightOf(mine) + weightOf(theirs))
	}
	return p, m
}

// related says whether a job is similar at all. Grade and place alone never
// are, and nor is a skill named only in a description, which may be the
// company's "about us" text (ADR 0018). A role word such as "officer" needs
// the same grade beside it, unless the seed's title has no other kind.
func (s Seed) related(title, grade string, m Matched) bool {
	specific := func(w string) bool { return !generic[w] }
	switch {
	case slices.ContainsFunc(m.Title, specific) || len(s.skillsIn(title)) > 0:
		return true
	case len(m.Title) == 0:
		return false
	}
	return !slices.ContainsFunc(titleWords(s.Title, s.Grade), specific) ||
		share(gradeParts(grade), gradeParts(s.Grade))
}

func (s Seed) gradePoints(title, grade string) int {
	switch {
	case share(gradeParts(s.Grade), gradeParts(grade)):
		return sameGrade
	case nextTo(gradeParts(s.Grade), gradeParts(grade)):
		return nextGrade
	case s.Level != "" && level(title) == s.Level:
		return sameLevel
	}
	return 0
}

// nextTo reports any grade of a one step from any of b.
func nextTo(a, b []string) bool {
	return slices.ContainsFunc(a, func(x string) bool {
		return slices.ContainsFunc(b, func(y string) bool { return oneStep(x, y) })
	})
}

// oneStep reports grades of one category next to each other (P-3, P-4).
func oneStep(a, b string) bool {
	ma, mb := gradeValue.FindStringSubmatch(a), gradeValue.FindStringSubmatch(b)
	if ma == nil || mb == nil || ma[1] != mb[1] {
		return false
	}
	d := int(ma[2][0]) - int(mb[2][0])
	return d == 1 || d == -1
}

func (s Seed) placePoints(j source.Job) int {
	mine, theirs := placeWords(s.Location), placeWords(j.Location)
	switch {
	case len(mine) > 0 && slices.Equal(mine, theirs):
		return samePlace
	case share(mine, theirs) || isRemote(s.Location, s.workMode) && isRemote(j.Location, j.WorkMode):
		return nearPlace
	}
	return 0
}

func share(a, b []string) bool {
	return slices.ContainsFunc(a, func(w string) bool { return slices.Contains(b, w) })
}

func isRemote(location, workMode string) bool {
	return workMode == "wfh" || workMode == "wfa" || strings.Contains(strings.ToLower(location), "remote")
}
