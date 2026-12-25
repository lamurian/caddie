package posting

import (
	"errors"
	"fmt"
	"html"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/lamurian/caddie/internal/source"
)

// ErrInput marks pasted text that cannot be used (exit code 2 in the CLI).
var ErrInput = errors.New("bad pasted text")

// MaxText is the most pasted text that is read, in bytes.
const MaxText = 1 << 20

func cleanText(raw string) (string, error) {
	if len(raw) > MaxText {
		return "", fmt.Errorf("%w: over %d bytes", ErrInput, MaxText)
	}
	raw = strings.ReplaceAll(strings.TrimPrefix(raw, "\ufeff"), "\r\n", "\n")
	switch {
	case !utf8.ValidString(raw) || strings.ContainsRune(raw, 0):
		return "", fmt.Errorf("%w: not a UTF-8 text file (paste the text, not a PDF or document)", ErrInput)
	case strings.TrimSpace(raw) == "":
		return "", fmt.Errorf("%w: it is empty", ErrInput)
	}
	return strings.TrimSpace(raw), nil
}

// label matches a "Name: value" line, Markdown marks around either ignored.
func label(names string) *regexp.Regexp {
	return regexp.MustCompile(`(?im)^[ \t>*_#-]*(?:` + names + `)[ \t*_]*:[ \t*_]*([^\n]*?)[ \t*_]*$`)
}

var (
	titleLabel    = label(`job title|position title|post title|functional title|title|position|vacancy`)
	companyLabel  = label(`company|organi[sz]ation|employer|hiring organi[sz]ation`)
	locationLabel = label(`location|duty station|place of work`)
	gradeLabel    = label(`grade|level`)
	contractLabel = label(`contract type|type of contract|appointment type|contract duration|contract`)
	topHeading    = regexp.MustCompile(`(?m)^#[ \t]+([^\n]+?)[ \t#]*$`)
)

// value is the first match of re in text, or "" when it is too long to be a
// name.
func value(re *regexp.Regexp, text string) string {
	for _, m := range re.FindAllStringSubmatch(text, -1) {
		if v := strings.Join(strings.Fields(m[1]), " "); v != "" && utf8.RuneCountInString(v) <= 150 {
			return v
		}
	}
	return ""
}

// parseText reads what a pasted posting states in so many words; it guesses
// nothing from the position of a line.
func parseText(text string) source.Job {
	j := source.Job{
		Source: Pasted, Title: firstSet(value(titleLabel, text), value(topHeading, text)),
		Company: value(companyLabel, text), Location: value(locationLabel, text),
		Contract: value(contractLabel, text),
		Deadline: source.Deadline(strings.Join(strings.Fields(text), " ")),
	}
	j.WorkMode = source.WorkMode(j.Location, j.Title)
	if s := source.StatedSalaries(text); len(s) == 1 {
		j.SalaryMin, j.SalaryMax, j.SalaryCurrency, j.SalaryPeriod = s[0].Min, s[0].Max, s[0].Currency, s[0].Period
	}
	return j
}

// statedGrade is the grade of the title, else of a "Grade:" line.
func statedGrade(title, text string) string {
	return firstSet(source.Grade(title), source.Grade("x ("+value(gradeLabel, text)+")"))
}

var (
	listLine = regexp.MustCompile(`^(?:[-*•·▪◦‣]|\d{1,2}[.)])[ \t]+`)
	hashLine = regexp.MustCompile(`^#{1,6}[ \t]+`)
)

// textHTML marks up pasted lines so Extract can sort them into sections.
func textHTML(text string) string {
	var b strings.Builder
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		tag := "p"
		switch {
		case line == "":
			continue
		case hashLine.MatchString(line):
			tag, line = "h3", hashLine.ReplaceAllString(line, "")
		case listLine.MatchString(line):
			tag, line = "li", listLine.ReplaceAllString(line, "")
		case headingLine(line):
			tag, line = "h3", strings.Trim(line, "*_: ")
		}
		line = strings.ReplaceAll(line, "**", "")
		fmt.Fprintf(&b, "<%s>%s</%s>", tag, html.EscapeString(line), tag)
	}
	return b.String()
}

// headingLine is a short line that names a section and ends like a title.
func headingLine(line string) bool {
	bare := strings.Trim(line, "*_: ")
	_, known := classify(bare)
	return known && utf8.RuneCountInString(bare) <= 60 && len(strings.Fields(bare)) <= 6 &&
		!strings.ContainsAny(bare, ".!?,;:")
}
