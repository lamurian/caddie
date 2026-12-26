package salary

import (
	"slices"
	"strings"
)

// occupations maps title words to ISCO-08 major groups, managers first. Only
// words that leave little doubt are listed; other titles need --isco.
var occupations = []struct {
	group string
	words []string
}{
	{"1", []string{"manager", "director", "head", "chief"}},
	{"2", []string{"scientist", "engineer", "developer", "economist", "statistician", "biostatistician",
		"epidemiologist", "analyst", "researcher", "lecturer", "professor", "physician", "lawyer", "architect"}},
	{"3", []string{"technician"}},
	{"4", []string{"clerk", "secretary"}},
}

// iscoOf is the ISCO-08 major group a job title names, or "".
func iscoOf(title string) string {
	words := strings.Fields(placeWords(title))
	for _, o := range occupations {
		if slices.ContainsFunc(o.words, func(w string) bool { return slices.Contains(words, w) }) {
			return o.group
		}
	}
	return ""
}
