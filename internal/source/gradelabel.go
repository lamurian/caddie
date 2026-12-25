package source

import (
	"regexp"
	"strings"
)

// gradeToken is one grade: the UN common system (P, D, G, FS, NO and intern
// levels), ADB (TI, TL, M), the World Bank Group (GA–GK, EC) and IsDB (E).
const gradeToken = `(?:NO[- ]?[A-E]|TI ?[1-4]|TL ?[1-8]|M ?[1-3]|EC ?[1-5]|G[A-K]|FS[- ]?[4-7]|` +
	`P[- ]?[1-7]|D[- ]?[12]|G[- ]?[1-7]|I[- ]?[1-9]|E[- ]?[1-9])`

var (
	firstGrade = regexp.MustCompile(`^(?:(?:GRADE|LEVEL) )?(` + gradeToken + `)\b`)
	// After a slash a bare number or letter repeats the grade's letters
	// ("TI 1/2", "NO-B/C"); after a dash or "or" the grade is written out.
	nextGrade  = regexp.MustCompile(`^\s*(?:/\s*(` + gradeToken + `|[1-9A-E])|(?:-|–|\bOR\b)\s*(` + gradeToken + `))\b`)
	hyphenated = regexp.MustCompile(`^(P|D|G|FS|I)([1-9])$`)
)

// LabelGrade reads the value of a "Grade" label, such as "TI1" or "P4", and
// returns "" when it does not start with a grade. Two grades are both kept,
// joined by a slash ("TI1/TI2"): none is chosen.
func LabelGrade(value string) string {
	s := strings.ToUpper(strings.Join(strings.Fields(value), " "))
	if s == "CON" {
		return s // the UN's consultancy level
	}
	m := firstGrade.FindStringSubmatchIndex(s)
	if m == nil {
		return ""
	}
	grades := []string{compact(s[m[2]:m[3]])}
	for rest := s[m[1]:]; ; {
		n := nextGrade.FindStringSubmatch(rest)
		if n == nil {
			break
		}
		next, last := compact(firstNonEmpty(n[1], n[2])), grades[len(grades)-1]
		if len(next) == 1 {
			next = last[:len(last)-1] + next
		}
		grades = append(grades, next)
		rest = rest[len(n[0]):]
	}
	for i, g := range grades {
		grades[i] = hyphenate(g)
	}
	return strings.Join(grades, "/")
}

func compact(grade string) string { return strings.NewReplacer(" ", "", "-", "").Replace(grade) }

// hyphenate writes a grade as Grade does: "P-4" and "NO-B", but "TI1", "GF".
func hyphenate(g string) string {
	if strings.HasPrefix(g, "NO") {
		return "NO-" + g[2:]
	}
	return hyphenated.ReplaceAllString(g, "$1-$2")
}

// SplitGrades lists the grades a posting's grade field holds: "TI1/TI2" is
// two, and "NO-B/C" is NO-B and NO-C. A value without a slash is kept as it is.
func SplitGrades(value string) []string {
	if !strings.Contains(value, "/") {
		return []string{value}
	}
	out := slashed(value)
	// The label's form expands "NO-B/C", unless it would drop a grade it
	// does not know.
	if known := slashed(LabelGrade(value)); len(known) >= len(out) {
		return known
	}
	return out
}

func slashed(value string) []string {
	var out []string
	for _, g := range strings.Split(value, "/") {
		if g = strings.TrimSpace(g); g != "" {
			out = append(out, g)
		}
	}
	return out
}

// TitleGrade is the grade a job title states, such as "P-3", or both of a
// title that states two ("Officer (P3/P4)"), or "".
func TitleGrade(title string) string {
	m := gradePattern.FindStringSubmatchIndex(title)
	if m == nil {
		return ""
	}
	return LabelGrade(title[m[2]:])
}
