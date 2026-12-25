package posting

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/lamurian/caddie/internal/source"
)

var (
	// numberedPara is a paragraph typed as one entry of a numbered list.
	numberedPara = regexp.MustCompile(`^(\d{1,2})[.)]\s*(\p{Lu}.*)$`)
	// strayStop is a full stop left before a paragraph's first word.
	strayStop = regexp.MustCompile(`^\.\s*(\p{Lu}\p{Ll}*\s)`)
)

// minItemWords is what every entry has when nothing else marks a list.
const minItemWords = 3

// listify turns the lists a page writes as text into list items: bullet signs
// inside one block, and numbered paragraphs that follow each other.
func listify(blocks []source.Block) []source.Block {
	var out []source.Block
	for _, b := range numberedItems(blocks) {
		if b.Kind == source.Para && !strings.HasPrefix(b.Text, ".Net ") {
			b.Text = strayStop.ReplaceAllString(b.Text, "$1")
		}
		out = append(out, splitBullets(b)...)
	}
	return out
}

// numberedItems makes items of two or more paragraphs numbered in turn.
func numberedItems(blocks []source.Block) []source.Block {
	out := slices.Clone(blocks)
	for i := 1; i < len(blocks); i++ {
		before, first := number(blocks[i-1])
		n, rest := number(blocks[i])
		if before == 0 || n != before+1 {
			continue
		}
		out[i-1] = source.Block{Kind: source.Item, Text: first}
		out[i] = source.Block{Kind: source.Item, Text: rest}
	}
	return out
}

// number is the list number and text of a numbered paragraph, or 0.
func number(b source.Block) (int, string) {
	m := numberedPara.FindStringSubmatch(b.Text)
	if b.Kind != source.Para || m == nil {
		return 0, ""
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, ""
	}
	return n, m[2]
}

// splitBullets makes an item of each entry of a list written inside one block;
// what comes before the first sign keeps the block's kind.
func splitBullets(b source.Block) []source.Block {
	if b.Kind == source.Heading {
		return []source.Block{b}
	}
	parts := cutAtBullets(b.Text)
	lead, items := parts[0], slices.DeleteFunc(parts[1:], func(s string) bool { return s == "" })
	if len(items) < 2 || !isList(lead, items) {
		return []source.Block{b}
	}
	var out []source.Block
	if lead != "" {
		out = append(out, source.Block{Kind: b.Kind, Text: lead})
	}
	for _, item := range items {
		out = append(out, source.Block{Kind: source.Item, Text: item})
	}
	return out
}

// cutAtBullets splits text at its bullet signs; the first part precedes them.
func cutAtBullets(text string) []string {
	runes := []rune(text)
	var parts []string
	from := 0
	for i := range runes {
		if isBullet(runes, i) {
			parts = append(parts, strings.TrimSpace(string(runes[from:i])))
			from = i + 1
		}
	}
	return append(parts, strings.TrimSpace(string(runes[from:])))
}

// isBullet reports whether runes[i] is a bullet sign. A middle dot is one only
// with space around it and a capital after it: elsewhere it is part of a word
// ("col·legi") or a multiplication dot.
func isBullet(runes []rune, i int) bool {
	switch runes[i] {
	case '•', '▪':
		return true
	case '·':
		return spaced(runes, i-1) && spaced(runes, i+1) && unicode.IsUpper(after(runes, i))
	}
	return false
}

// spaced reports whether position i is a space or outside the text.
func spaced(runes []rune, i int) bool {
	return i < 0 || i >= len(runes) || unicode.IsSpace(runes[i])
}

// after is the first rune beyond i that is no space.
func after(runes []rune, i int) rune {
	for _, r := range runes[i+1:] {
		if !unicode.IsSpace(r) {
			return r
		}
	}
	return 0
}

// isList tells a list from signs used as separators: the signs open the
// block or follow a sentence, or every entry says something.
func isList(lead string, items []string) bool {
	if lead == "" || slices.ContainsFunc(append([]string{lead}, items[:len(items)-1]...), endsSentence) {
		return true
	}
	return !slices.ContainsFunc(items, func(s string) bool { return len(strings.Fields(s)) < minItemWords })
}

func endsSentence(s string) bool {
	return s != "" && strings.ContainsRune(".:;!?", rune(s[len(s)-1]))
}
