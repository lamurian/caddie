package salary

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/lamurian/caddie/internal/paydata"
	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

// portalOf finds the portal config of a posting: by its source, by its URL,
// else by a company named exactly like the portal or its file. Another
// organisation of the same pay system is not guessed.
func portalOf(p workspace.Posting, portals []source.Portal) source.Portal {
	for _, c := range portals {
		if p.Source == c.SourceName() {
			return c
		}
	}
	if c, _, ok := source.PortalFor(portals, p.URL); ok {
		return c
	}
	company := workspace.Slug(p.Company)
	for _, c := range portals {
		if company != "" && (company == c.Org || company == workspace.Slug(c.Name)) {
			return c
		}
	}
	return source.Portal{}
}

// payScales looks the grade up on the scales the portal names. The scale that
// lists the grade answers; the post's kind and place may still refuse it. A
// posting with two grades gets a figure for each, never one range for both.
func (b *builder) payScales() error {
	names := b.portal.PayScales
	switch {
	case b.portal.Org == "":
		b.miss(KindPayScale, "official pay scale", fmt.Sprintf(
			"no portals/ config matches %q; a pay scale is never guessed", b.in.Posting.Company), "")
	case len(names) == 0:
		b.miss(KindPayScale, "official pay scale",
			fmt.Sprintf("portals/%s.yml names no pay scale", b.portal.Org), "")
	}
	scales, err := b.loadScales(names)
	if err != nil {
		return err
	}
	grades := source.SplitGrades(b.in.Posting.Grade)
	for _, grade := range grades {
		for _, s := range listing(scales, grade) {
			b.scale(s, grade, len(grades) > 1)
		}
	}
	return nil
}

// listing are the scales that list the grade, else all of them.
func listing(scales []*Scale, grade string) []*Scale {
	listed := slices.DeleteFunc(slices.Clone(scales), func(s *Scale) bool {
		_, _, err := s.grade(grade)
		return err != nil
	})
	if len(listed) == 0 {
		return scales
	}
	return listed
}

// loadScales loads the named scales. A missing file and an unavailable scale
// are gaps.
func (b *builder) loadScales(names []string) ([]*Scale, error) {
	var out []*Scale
	for _, name := range names {
		s, err := Load(b.in.ScaleDir, name)
		switch {
		case errors.Is(err, ErrNoScale):
			b.miss(KindPayScale, name, fmt.Sprintf("%s/%s.yml does not exist", Dir, name), "")
		case err != nil:
			return nil, err
		case s.Status == StatusUnavailable:
			b.miss(KindPayScale, s.Name, fmt.Sprintf(
				"no pay scale is published (checked %s); ask for the range of grade %q",
				s.CheckedOn, b.in.Posting.Grade), s.Checked)
		default:
			out = append(out, s)
		}
	}
	return out, nil
}

// scale adds what one scale says about one grade of the posting; labelled
// marks the figure with it, for a posting that states several.
func (b *builder) scale(s *Scale, grade string, labelled bool) {
	p := b.in.Posting
	r, err := s.Lookup(Query{
		Grade: grade, Station: p.Location, Contract: p.Contract, Title: p.Title, Today: b.today,
	})
	switch {
	case errors.Is(err, ErrUnknownGrade) && grade == "":
		b.miss(KindPayScale, s.Name, "the posting states no grade; the scale lists "+
			strings.Join(slices.Sorted(maps.Keys(s.Grades)), ", "), s.Source)
	case err != nil:
		b.miss(KindPayScale, s.Name, err.Error(), s.Source)
	default:
		f := scaleFigure(s, r)
		if labelled {
			f.Grade, f.Range.Of = r.Grade, "grade "+r.Grade+", "+f.Range.Of
		}
		b.add(f)
	}
}

// scaleFigure puts the take-home range first when the post adjustment is
// known, else the scale's own figures.
func scaleFigure(s *Scale, r Result) Figure {
	low, high, of := r.First.Amount, r.Last.Amount, "first to last step"
	if len(s.Grades[r.Grade].Steps) == 0 {
		of = "minimum to maximum of the salary range"
	}
	of += ", " + r.Basis + " base"
	if a := r.PostAdjustment; a != nil && a.Known {
		low, high = r.First.TakeHome, r.Last.TakeHome
		of += " plus post adjustment for " + a.Station
	}
	return Figure{
		Kind: KindPayScale, Source: r.Name, URL: s.Source, Date: s.Effective,
		Currency: r.Currency, Period: r.Period, Basis: r.Basis, Conditional: r.Conditional,
		Range: &paydata.Range{Low: low, High: high, Of: of}, Scale: &r, Notes: scaleNotes(r),
	}
}

func scaleNotes(r Result) []string {
	notes := []string{"a pay scale has no mean or median"}
	if r.Midpoint != nil {
		notes = append(notes, fmt.Sprintf("%.0f is the range midpoint, not a median", r.Midpoint.Amount))
	}
	if e := r.EntryRule; e != nil {
		label := "usual entry step"
		if e.Assumption {
			label = "assumed entry step"
		}
		notes = append(notes, strings.TrimSpace(fmt.Sprintf("%s %d: %s", label, e.Step, e.Note)))
	}
	if a := r.PostAdjustment; a != nil && a.Note != "" {
		notes = append(notes, a.Note)
	}
	if r.Note != "" {
		notes = append(notes, r.Note)
	}
	return append(notes, r.Warnings...)
}
