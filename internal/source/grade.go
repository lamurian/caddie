package source

import (
	"regexp"
	"strings"
)

// gradePattern matches a UN common system grade set apart in a title: in
// parentheses, or after a comma or dash and before the end or more
// punctuation. "Head, G7 Engagement" names no grade.
var gradePattern = regexp.MustCompile(`(?:\(|,\s*|\s[-–—]\s*)` +
	`(P[- ]?[1-7]|D[- ]?[12]|G[- ]?[1-7]|NO[- ]?[A-E]|FS[- ]?[4-7])(?:\s*[),(/]|\s*$)`)

// Grade is the grade a job title states, such as "P-3", or "".
func Grade(title string) string {
	m := gradePattern.FindStringSubmatch(title)
	if m == nil {
		return ""
	}
	g := strings.NewReplacer("-", "", " ", "").Replace(m[1])
	letters := strings.TrimRight(g, "0123456789")
	if strings.HasPrefix(g, "NO") {
		letters = "NO"
	}
	return letters + "-" + g[len(letters):]
}
