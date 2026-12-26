package source

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// labelled is one "label, value" pair a page shows.
type labelled struct{ label, value string }

// maxValue is the longest value taken for a field, in runes.
const maxValue = 150

var labelNote = regexp.MustCompile(`\([^()]*\)`)

// labels lists the pairs of an HTML document or fragment: table rows of two
// cells, <dt>/<dd> pairs and "Label: value" lines.
func labels(doc string) []labelled {
	root, err := html.Parse(strings.NewReader(doc))
	if err != nil {
		return nil
	}
	var out []labelled
	collectPairs(root, &out)
	for _, line := range strings.Split(PageText(doc), "\n") {
		if label, value, ok := strings.Cut(line, ":"); ok {
			addPair(&out, label, value)
		}
	}
	return out
}

func collectPairs(n *html.Node, out *[]labelled) {
	if n.Type == html.ElementNode && hidden(n) {
		return
	}
	switch n.DataAtom {
	case atom.Tr:
		// A row of two headers heads a table: it labels nothing.
		if c := cells(n); len(c) == 2 && (c[0].DataAtom != atom.Th || c[1].DataAtom != atom.Th) {
			addPair(out, nodeText(c[0]), nodeText(c[1]))
		}
	case atom.Dt:
		if dd := nextElement(n); dd != nil && dd.DataAtom == atom.Dd {
			addPair(out, nodeText(n), nodeText(dd))
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		collectPairs(c, out)
	}
}

func cells(tr *html.Node) []*html.Node {
	var out []*html.Node
	for c := tr.FirstChild; c != nil; c = c.NextSibling {
		if c.DataAtom == atom.Td || c.DataAtom == atom.Th {
			out = append(out, c)
		}
	}
	return out
}

func nextElement(n *html.Node) *html.Node {
	for s := n.NextSibling; s != nil; s = s.NextSibling {
		if s.Type == html.ElementNode {
			return s
		}
	}
	return nil
}

// addPair records a pair under its normalised label: lower case, without a
// colon, asterisk or note in parentheses.
func addPair(out *[]labelled, label, value string) {
	label = strings.ToLower(strings.Trim(labelNote.ReplaceAllString(label, ""), " \t\r\n\u00a0:*"))
	label = strings.Join(strings.Fields(label), " ")
	value = strings.Join(strings.Fields(value), " ")
	if label != "" && value != "" && utf8.RuneCountInString(value) <= maxValue {
		*out = append(*out, labelled{label, value})
	}
}

// firstLabelled is the first value read accepts, trying the names in order.
func firstLabelled(pairs []labelled, names []string, read func(string) string) string {
	for _, name := range names {
		for _, p := range pairs {
			if p.label != name {
				continue
			}
			if v := read(p.value); v != "" {
				return v
			}
		}
	}
	return ""
}
