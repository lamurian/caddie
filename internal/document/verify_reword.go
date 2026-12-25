package document

import (
	"regexp"
	"strings"
)

// Rewording is a bullet of a history entry that is not worded as in the
// history: a notice for the user, never a failure. History is the closest
// bullet of the same entry, "" when that entry has none. Line is 1-based.
type Rewording struct {
	Line    int    `json:"line"`
	Text    string `json:"text"`
	History string `json:"history"`
}

// verifyEmphasisRe is Markdown emphasis and code marks; "_" only at the
// edge of a word, so "snake_case" keeps it.
var verifyEmphasisRe = regexp.MustCompile("[*`]+|\\b_+|_+\\b")

// reworded compares each bullet of each "###" block, from line index from,
// with the bullets of the history entry or work that block names. A block
// that names none is skipped: its title is already untraceable.
func (c *verifyCorpus) reworded(lines []string, from int) []Rewording {
	out := []Rewording{}
	for _, e := range draftEntries(lines, from) {
		history, ok := c.entryBullets(e.title, e.fields)
		if !ok {
			continue
		}
		for _, b := range e.bullets {
			if h, differs := closestBullet(b.text, history); differs {
				out = append(out, Rewording{Line: b.n, Text: b.text, History: h})
			}
		}
	}
	return out
}

// entryBullets returns the bullets of the records titled title that
// explain most fields; records that tie are pooled, in history order.
func (c *verifyCorpus) entryBullets(title string, fields []verifyLine) (bullets []string, found bool) {
	parts, fewest := fieldParts(fields), 0
	for _, r := range c.records {
		if r.title != foldField(title) {
			continue
		}
		n := len(r.unmatched(parts))
		if !found || n < fewest {
			bullets, fewest, found = nil, n, true
		}
		if n == fewest {
			bullets = append(bullets, r.bullets...)
		}
	}
	return bullets, found
}

// closestBullet returns the history bullet sharing the largest part of its
// words with text (Dice coefficient; the earlier one wins a tie) and
// whether text differs from it.
func closestBullet(text string, history []string) (closest string, differs bool) {
	want := normBullet(text)
	words := wordSetOf(want)
	score, total := -1, 1
	for _, h := range history {
		norm := normBullet(h)
		if norm == want {
			return h, false
		}
		other := wordSetOf(norm)
		s, t := 2*shared(words, other), max(len(words)+len(other), 1)
		if s*total > score*t {
			closest, score, total = h, s, t
		}
	}
	return closest, true
}

// normBullet removes what does not change a bullet's wording: emphasis,
// spacing, case (and diacritics, as for claims) and end punctuation.
func normBullet(s string) string {
	s = foldClaim(verifyEmphasisRe.ReplaceAllString(s, ""))
	return strings.TrimRight(strings.Join(strings.Fields(s), " "), " .,;:!?…")
}

func wordSetOf(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range contentTokens(s) {
		if w != "" {
			m[w] = true
		}
	}
	return m
}

func shared(a, b map[string]bool) (n int) {
	for w := range a {
		if b[w] {
			n++
		}
	}
	return n
}
