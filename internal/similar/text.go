package similar

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/lamurian/caddie/internal/source"
)

func set(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

var (
	// filler words name nothing: two titles sharing one are not alike. Level
	// words are here too; the level is scored on its own.
	filler = set("a an and at de for in of on or the to with m f d w x remote hybrid " +
		"temporary job opening vacancy position roster term fixed " +
		"senior sr junior jr lead principal entry level mid intern internship trainee graduate")
	// generic words say what kind of role it is, not what it is about.
	generic = set("officer specialist manager management consultant associate assistant advisor adviser " +
		"analyst coordinator director head chief expert technical professional staff engineer " +
		"national international regional global programme program project operations " +
		"service support unit team department")
	// levels maps a title word to the level it states.
	levels = map[string]string{"intern": "intern", "internship": "intern", "trainee": "intern",
		"junior": "junior", "jr": "junior", "entry": "junior", "graduate": "junior",
		"senior": "senior", "sr": "senior", "lead": "lead", "principal": "lead",
		"head": "director", "chief": "director", "director": "director"}
	placeFiller = set("the of and headquarters hq office region city area greater new san remote hybrid on site")
	legalWords  = set("the inc ltd llc gmbh bv b v ag sa plc corp corporation co company group limited")
)

// words splits text into lowercase runs of letters and digits.
func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

var gradeValue = regexp.MustCompile(`^(P|D|G|NO|FS)[- ]?([1-7A-E])$`)

// gradeParts lists the grades of a value such as "TI1/TI2", each written one
// way; a job with two grades matches either.
func gradeParts(value string) []string {
	var out []string
	for _, g := range source.SplitGrades(value) {
		if g = oneGrade(g); g != "" {
			out = append(out, g)
		}
	}
	return out
}

// normalGrade is the grades of a value, written one way.
func normalGrade(s string) string { return strings.Join(gradeParts(s), "/") }

// oneGrade writes P-3, P3 and "P 3" alike; other grades stay as stated.
func oneGrade(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	if m := gradeValue.FindStringSubmatch(s); m != nil {
		return m[1] + "-" + m[2]
	}
	return s
}

// gradeOf is the grade stated on its own, else the one in the title.
func gradeOf(title, stated string) string {
	if stated != "" {
		return normalGrade(stated)
	}
	return source.TitleGrade(title)
}

// withoutGrade replaces every spelling of each of the grades in title with a
// space, or with the grade written without its hyphen.
func withoutGrade(title, grade string, spell bool) string {
	for _, g := range gradeParts(grade) {
		letters, number, ok := strings.Cut(g, "-")
		if !ok {
			continue
		}
		by := " "
		if spell {
			by = " " + letters + number + " "
		}
		re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(letters) + `[- ]?` + regexp.QuoteMeta(number) + `\b`)
		title = re.ReplaceAllString(title, by)
	}
	return title
}

// singular drops a plural s, so that "systems" matches "system".
func singular(w string) string {
	if len(w) > 3 && strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss") &&
		!strings.HasSuffix(w, "is") && !strings.HasSuffix(w, "us") {
		return w[:len(w)-1]
	}
	return w
}

func isNumber(w string) bool { return strings.Trim(w, "0123456789") == "" }

// titleWords are the words a title is matched by, in order, once each.
func titleWords(title, grade string) []string {
	out := []string{}
	for _, w := range words(withoutGrade(title, grade, false)) {
		if w = singular(w); !filler[w] && !isNumber(w) && !slices.Contains(out, w) {
			out = append(out, w)
		}
	}
	return out
}

// titleKey is equal for two spellings of one title: punctuation, the grade's
// form and reference numbers do not count.
func titleKey(title, grade string) string {
	var out []string
	for _, w := range words(withoutGrade(title, grade, true)) {
		if !isNumber(w) {
			out = append(out, w)
		}
	}
	return strings.Join(out, " ")
}

// level is the level the title states, or "".
func level(title string) string {
	for _, w := range words(title) {
		if l := levels[w]; l != "" {
			return l
		}
	}
	return ""
}

// employerKey is equal for two spellings of one organisation's name.
func employerKey(name string) string {
	var out strings.Builder
	for _, w := range words(name) {
		if !legalWords[w] {
			out.WriteString(w)
		}
	}
	return out.String()
}

// placeWords are the words a location is matched by, sorted, once each.
func placeWords(location string) []string {
	out := []string{}
	for _, w := range words(location) {
		if !placeFiller[w] && !isNumber(w) {
			out = append(out, w)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

var phraseBreak = regexp.MustCompile(`[,()|/:]|\s[-–—]\s`)

// phrases are the title's first two parts without grade, level or markers,
// for the sources that search on their server.
func phrases(title, grade string) []string {
	var out []string
	for _, part := range phraseBreak.Split(withoutGrade(title, grade, false), -1) {
		ws := words(part)
		for len(ws) > 0 && (filler[ws[0]] || isNumber(ws[0])) {
			ws = ws[1:]
		}
		for len(ws) > 0 && (filler[ws[len(ws)-1]] || isNumber(ws[len(ws)-1])) {
			ws = ws[:len(ws)-1]
		}
		if p := strings.Join(ws, " "); p != "" && len(out) < 2 && !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return out
}
