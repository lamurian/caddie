package salary

import "strings"

// gradeKey makes "P3", "P-3" and "p 3" one grade.
func gradeKey(grade string) string {
	drop := strings.NewReplacer(" ", "", "-", "", "_", "", ".", "")
	return strings.ToUpper(drop.Replace(strings.TrimSpace(grade)))
}

func (s *Scale) validateGrades() error {
	if len(s.Grades) == 0 {
		return bad("an available scale needs grades")
	}
	seen := map[string]string{}
	for name, g := range s.Grades {
		key := gradeKey(name)
		if other, ok := seen[key]; ok || key == "" {
			return bad("grades %q and %q are the same or empty", name, other)
		}
		seen[key] = name
		if err := g.validate(s.Basis); err != nil {
			return bad("grade %s: %v", name, err)
		}
	}
	return nil
}

func (g Grade) validate(basis string) error {
	if len(g.Steps) == 0 {
		return g.validateRange()
	}
	if g.Min != 0 || g.Mid != 0 || g.Max != 0 {
		return bad("has both steps and a min or max")
	}
	if !ascending(g.Steps) {
		return bad("steps must be positive and ascending")
	}
	if len(g.GrossSteps) == 0 {
		return nil
	}
	return g.validateGross(basis)
}

func (g Grade) validateGross(basis string) error {
	if basis != BasisNet || len(g.GrossSteps) != len(g.Steps) || !ascending(g.GrossSteps) {
		return bad("gross_steps must ascend and match the steps of a net scale")
	}
	for i, net := range g.Steps {
		if g.GrossSteps[i] < net {
			return bad("gross step %d is below net", i+1)
		}
	}
	return nil
}

func (g Grade) validateRange() error {
	if len(g.GrossSteps) > 0 {
		return bad("gross_steps without steps")
	}
	values := []float64{g.Min, g.Max}
	if g.Mid != 0 {
		values = []float64{g.Min, g.Mid, g.Max}
	}
	if !ascending(values) {
		return bad("needs steps, or a positive min below max with mid between")
	}
	return nil
}

func ascending(values []float64) bool {
	last := 0.0
	for _, v := range values {
		if v <= last {
			return false
		}
		last = v
	}
	return true
}
