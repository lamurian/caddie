package briefing

import (
	"fmt"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// flat makes text from a posting, a finding or a table one harmless line of
// at most max characters: no line break, control character or HTML, so it
// cannot start a heading or forge a slot marker.
func flat(s string, max int) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case unicode.IsControl(r), unicode.Is(unicode.Cf, r):
			return -1
		case r == '<':
			return '‹'
		case r == '>':
			return '›'
		}
		return r
	}, s)
	out := []rune(strings.Join(strings.Fields(s), " "))
	if len(out) > max {
		return strings.TrimSpace(string(out[:max-1])) + "…"
	}
	return string(out)
}

var (
	markup  = strings.NewReplacer(`\`, `\\`, "`", "\\`", "*", `\*`, "[", `\[`, "]", `\]`)
	ordered = regexp.MustCompile(`^(\d{1,9})([.)])( |$)`)
)

// md is flat text that Markdown shows as written.
func md(s string, max int) string {
	s = markup.Replace(flat(s, max))
	if s != "" && strings.ContainsRune("#-+=", rune(s[0])) {
		return `\` + s
	}
	return ordered.ReplaceAllString(s, `$1\$2$3`)
}

// maxURL keeps a link from filling the page.
const maxURL = 500

// link renders a web address, or "" when s is not a usable one.
func link(s string) string {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range u.String() {
		if r <= ' ' || strings.ContainsRune("<>()[]`\"\\", r) || unicode.Is(unicode.Cf, r) {
			b.WriteString(url.PathEscape(string(r)))
			continue
		}
		b.WriteRune(r)
	}
	if b.Len() > maxURL {
		return fmt.Sprintf("(long link on %s)", flat(u.Host, 60))
	}
	return "<" + b.String() + ">"
}

// amount writes 50000 as 50,000 and 23.5 as 23.50.
func amount(v float64) string {
	s := strconv.FormatFloat(v, 'f', 2, 64)
	s = strings.TrimSuffix(s, ".00")
	whole, frac, _ := strings.Cut(s, ".")
	if math.Abs(v) >= 1000 {
		for i := len(whole) - 3; i > 0 && whole[i-1] != '-'; i -= 3 {
			whole = whole[:i] + "," + whole[i:]
		}
	}
	if frac != "" {
		return whole + "." + frac
	}
	return whole
}

// spread writes a low and a high value.
func spread(low, high float64) string {
	if low == high {
		return amount(low)
	}
	return amount(low) + " to " + amount(high)
}

// more says how many entries a list left out and where to see them.
func more(total, shown int, command string) string {
	if total <= shown {
		return ""
	}
	return fmt.Sprintf(" (and %d more: `%s`)", total-shown, command)
}
