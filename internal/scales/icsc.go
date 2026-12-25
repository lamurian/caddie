package scales

import (
	"context"
	"encoding/xml"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lamurian/caddie/internal/salary"
)

// icsc reads the UN common system: the salary scale, the post adjustment and
// the duty stations, all from the XML the ICSC publishes. All three must be
// read, or nothing is written.
func (f *Fetcher) icsc(ctx context.Context, r Recipe) (output, error) {
	s := base(r)
	if err := f.unScale(ctx, r.Fetch, &s); err != nil {
		return output{}, err
	}
	stations, err := f.postAdjustment(ctx, r.Fetch.PostAdjustment, s.PostAdjustment)
	if err != nil {
		return output{}, err
	}
	duty, err := f.dutyStations(ctx, r.Fetch.DutyStations)
	if err != nil {
		return output{}, err
	}
	return output{scale: s, tables: map[string]any{
		s.PostAdjustment.StationsFile:     map[string]any{"stations": stations},
		s.PostAdjustment.DutyStationsFile: duty,
	}}, nil
}

func (f *Fetcher) unScale(ctx context.Context, fetch *Fetch, s *salary.Scale) error {
	links, err := f.links(ctx, fetch.Index)
	if err != nil {
		return err
	}
	found, month, ok := newest(links, f.Today, func(l link) (time.Time, bool) {
		if !strings.HasSuffix(l.url, ".xml") || !strings.Contains(l.url, "/SalaryScales/") {
			return time.Time{}, false
		}
		return monthOf(l.text)
	})
	if !ok {
		return unexpected("%s links no salary scale in XML", fetch.Index)
	}
	data, err := f.get(ctx, found.url)
	if err != nil {
		return err
	}
	var doc struct {
		Cells []cell `xml:"table1>Detail_Collection>Detail"`
	}
	if err := xml.Unmarshal(data, &doc); err != nil {
		return unexpected("%s: %v", found.url, err)
	}
	s.Source, s.Effective = found.url, month.Format(time.DateOnly)
	s.Grades, err = steps(doc.Cells, fetch, month)
	return err
}

type cell struct {
	Year     int    `xml:"YEAR,attr"`
	Month    int    `xml:"MONTH,attr"`
	Category string `xml:"CATEGORY_ID,attr"`
	Grade    string `xml:"GRADE_ID,attr"`
	Step     string `xml:"STEP,attr"`
	Gross    string `xml:"GROSS_SAL,attr"`
	Net      string `xml:"NET_SAL,attr"`
}

// steps are the Professional and Director grades. The single rates of ASG and
// USG and the pay points beyond the last step ("PP1") are left out.
func steps(cells []cell, fetch *Fetch, month time.Time) (map[string]salary.Grade, error) {
	grades := map[string]salary.Grade{}
	for _, c := range cells {
		category := strings.TrimSpace(c.Category)
		if category == "ASG" || category == "USG" || strings.HasPrefix(c.Step, "PP") {
			continue
		}
		if c.Year != month.Year() || c.Month != int(month.Month()) {
			return nil, unexpected("a row of %d-%02d in the scale of %s", c.Year, c.Month, month.Format("January 2006"))
		}
		name := category + "-" + strings.TrimSpace(c.Grade)
		if !slices.Contains(fetch.Grades, name) {
			return nil, unexpected("grade %q; expected %s", name, strings.Join(fetch.Grades, ", "))
		}
		g := grades[name]
		if err := addStep(&g, c); err != nil {
			return nil, unexpected("grade %s: %v", name, err)
		}
		grades[name] = g
	}
	return grades, checkSteps(grades, fetch)
}

// addStep appends the next step: the rows come in step order.
func addStep(g *salary.Grade, c cell) error {
	if c.Step != strconv.Itoa(len(g.Steps)+1) {
		return unexpected("step %q after %d steps", c.Step, len(g.Steps))
	}
	for _, v := range []struct {
		text string
		into *[]float64
	}{{c.Net, &g.Steps}, {c.Gross, &g.GrossSteps}} {
		n, err := strconv.ParseFloat(v.text, 64)
		if err != nil || n <= 0 || n != float64(int64(n)) {
			return unexpected("%q is not an amount", v.text)
		}
		*v.into = append(*v.into, n)
	}
	return nil
}

// checkSteps wants every expected grade, a plausible number of steps, and
// each step above the same step of the grade below.
func checkSteps(grades map[string]salary.Grade, fetch *Fetch) error {
	var below salary.Grade
	for _, name := range fetch.Grades {
		g, ok := grades[name]
		if !ok {
			return unexpected("grade %s is missing", name)
		}
		if err := fetch.Steps.check(len(g.Steps), "steps of grade "+name); err != nil {
			return err
		}
		for i := range min(len(g.Steps), len(below.Steps)) {
			if g.Steps[i] <= below.Steps[i] || g.GrossSteps[i] <= below.GrossSteps[i] {
				return unexpected("grade %s step %d is not above the grade below", name, i+1)
			}
		}
		below = g
	}
	return nil
}
