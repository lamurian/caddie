package document

import "strings"

// draftEntry is one "###" block of a draft with the list items under it,
// wrapped lines joined; a bullet is numbered by its first line.
type draftEntry struct {
	title   string
	fields  []verifyLine
	bullets []verifyLine
	open    bool // the last bullet may go on
	blank   bool // a blank line followed it
}

// draftEntries reads the "###" blocks from line index i. A block lasts to
// the next "#", "##" or "###" heading; list items outside one (a skills
// list) are left out.
func draftEntries(lines []string, i int) []draftEntry {
	var out []draftEntry
	inside := false
	for i < len(lines) {
		m := verifyHeadingRe.FindStringSubmatch(strings.TrimSpace(lines[i]))
		switch {
		case m != nil && len(m[1]) == 3:
			fields, next := entryFields(lines, i)
			out = append(out, draftEntry{title: m[2], fields: fields})
			inside, i = true, next
			continue
		case m != nil && len(m[1]) < 3:
			inside = false
		case inside:
			out[len(out)-1].take(i+1, lines[i])
		}
		i++
	}
	return out
}

// take reads one line of a block: a list marker starts a bullet; other
// text continues it, after a blank line only when indented.
func (e *draftEntry) take(n int, raw string) {
	t := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(raw), `\`))
	marker := verifyMarkerRe.FindString(t)
	indented := raw != strings.TrimLeft(raw, " \t")
	switch {
	case t == "":
		e.blank = true
		return
	case marker != "":
		e.bullets = append(e.bullets, verifyLine{n: n, text: t[len(marker):]})
		e.open = true
	case e.open && !verifyHeadingRe.MatchString(t) && (indented || !e.blank):
		e.bullets[len(e.bullets)-1].text += " " + t
	default:
		e.open = false
	}
	e.blank = false
}
