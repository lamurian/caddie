package briefing

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The slots the agent writes, one line each.
var slotNames = []string{"career", "leverage", "documents", "contact"}

const (
	emptySlot = "(not written yet)"
	maxSlot   = 160 // characters
)

var marker = regexp.MustCompile(`<!--\s*/?\s*slot:`)

// slot renders the marked place of name.
func slot(name string, texts map[string]string) string {
	text := texts[name]
	if text == "" {
		text = emptySlot
	}
	return fmt.Sprintf("<!-- slot:%s -->%s<!-- /slot:%s -->", name, text, name)
}

// readSlots takes the agent's text out of an earlier page. It refuses rather
// than lose or keep wrongly: broken or unknown markers, more than one line,
// too long, or a number that no input states. name is used in errors.
func readSlots(name, page string, facts map[string]bool) (map[string]string, error) {
	out := map[string]string{}
	for _, s := range slotNames {
		open, end := "<!-- slot:"+s+" -->", "<!-- /slot:"+s+" -->"
		_, rest, found := strings.Cut(page, open)
		text, _, closed := strings.Cut(rest, end)
		if !found || !closed || strings.Count(page, open) != 1 || strings.Count(page, end) != 1 {
			return nil, refuse(name, s, "its markers are missing or broken")
		}
		text = strings.TrimSpace(text)
		if text == emptySlot {
			continue
		}
		if why := unfit(text, facts); why != "" {
			return nil, refuse(name, s, why)
		}
		out[s] = text
	}
	if len(marker.FindAllString(page, -1)) != 2*len(slotNames) {
		return nil, refuse(name, "?", "the page has a slot marker that caddie did not write")
	}
	return out, nil
}

func refuse(page, slot, why string) error {
	return fmt.Errorf("%w: %s, slot %q: %s; edit it, or delete the page to start over", ErrSlot, page, slot, why)
}

// unfit says why a slot's text cannot be kept, or "".
func unfit(text string, facts map[string]bool) string {
	switch {
	case strings.ContainsAny(text, "\r\n\u2028\u2029"):
		return "it must be one line"
	case strings.Contains(text, "<!--"):
		return "it must not hold a comment"
	case utf8.RuneCountInString(text) > maxSlot:
		return fmt.Sprintf("it is over %d characters", maxSlot)
	}
	for _, n := range numbers(text) {
		if !facts[n] {
			return fmt.Sprintf("it states %s, a number no input holds", n)
		}
	}
	return ""
}

var (
	number = regexp.MustCompile(`\d{4}-\d{2}-\d{2}|\d+(?:,\d{3})*(?:\.\d+)?(?:[kM]\b)?`)
	scales = map[byte]float64{'k': 1e3, 'M': 1e6}
)

// numbers lists the numbers and dates of s, written one way each: 90k,
// 90,000 and 90000.00 are all 90000.
func numbers(s string) []string {
	var out []string
	for _, n := range number.FindAllString(s, -1) {
		if len(n) == 10 && n[4] == '-' {
			out = append(out, n)
			continue
		}
		n = strings.ReplaceAll(n, ",", "")
		factor := scales[n[len(n)-1]]
		if factor != 0 {
			n = n[:len(n)-1]
		} else {
			factor = 1
		}
		if v, err := strconv.ParseFloat(n, 64); err == nil {
			out = append(out, strconv.FormatFloat(v*factor, 'f', -1, 64))
		}
	}
	return out
}

// known is every number the inputs state; a date also gives its parts.
func known(texts ...[]byte) map[string]bool {
	out := map[string]bool{}
	for _, t := range texts {
		for _, n := range numbers(string(t)) {
			out[n] = true
			if len(n) == 10 && n[4] == '-' {
				for _, part := range numbers(strings.ReplaceAll(n, "-", " ")) {
					out[part] = true
				}
			}
		}
	}
	return out
}
