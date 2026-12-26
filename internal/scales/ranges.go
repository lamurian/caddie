package scales

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/lamurian/caddie/internal/salary"
)

var grouped = regexp.MustCompile(`^\d{1,3}(,\d{3})+$`)

// amount reads a whole figure written with thousands separators.
func amount(s string) (float64, error) {
	if !grouped.MatchString(s) {
		return 0, unexpected("%q is not an amount", s)
	}
	return strconv.ParseFloat(strings.ReplaceAll(s, ",", ""), 64)
}

// addRange takes the minimum, midpoint and maximum of a row; a grade must be
// expected and appear once.
func addRange(grades map[string]salary.Grade, f *Fetch, name string, cells []string) error {
	if !slices.Contains(f.Grades, name) {
		return unexpected("grade %q; expected %s", name, strings.Join(f.Grades, ", "))
	}
	if _, twice := grades[name]; twice {
		return unexpected("grade %s appears twice", name)
	}
	var v [3]float64
	for i, cell := range cells {
		var err error
		if v[i], err = amount(cell); err != nil {
			return err
		}
	}
	if v[0] >= v[2] || v[1] < v[0] || v[1] > v[2] {
		return unexpected("grade %s: minimum, midpoint and maximum are not in order", name)
	}
	grades[name] = salary.Grade{Min: v[0], Mid: v[1], Max: v[2]}
	return nil
}

// checkRanges wants every expected grade, each above the one below.
func checkRanges(grades map[string]salary.Grade, f *Fetch) error {
	var below salary.Grade
	for _, name := range f.Grades {
		g, ok := grades[name]
		if !ok {
			return unexpected("grade %s is missing", name)
		}
		if g.Min <= below.Min || g.Mid <= below.Mid || g.Max <= below.Max {
			return unexpected("grade %s is not above the grade below", name)
		}
		below = g
	}
	return nil
}
