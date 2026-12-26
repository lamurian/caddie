package source

import "regexp"

// gradePattern matches a UN common system grade set apart in a title: in
// parentheses, or after a comma or dash and before the end or more
// punctuation. "Head, G7 Engagement" names no grade.
var gradePattern = regexp.MustCompile(`(?:\(|,\s*|\s[-–—]\s*)` +
	`(P[- ]?[1-7]|D[- ]?[12]|G[- ]?[1-7]|NO[- ]?[A-E]|FS[- ]?[4-7])(?:\s*[),(/]|\s*$)`)
