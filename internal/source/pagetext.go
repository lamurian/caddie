package source

import (
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// unseen elements hold no text a reader takes to be about this posting.
// Unlike Blocks, forms stay: some careers sites wrap the whole page in one.
var unseen = map[atom.Atom]bool{atom.Script: true, atom.Style: true, atom.Noscript: true,
	atom.Head: true, atom.Template: true, atom.Svg: true, atom.Nav: true, atom.Aside: true,
	atom.Button: true, atom.Select: true}

// PageText is the visible text of an HTML page, one block per line. Scripts,
// navigation, sidebars and hidden elements are left out.
func PageText(doc string) string {
	root, err := html.Parse(strings.NewReader(doc))
	if err != nil {
		return ""
	}
	t := &pageLines{}
	t.walk(root)
	t.flush()
	return strings.Join(t.lines, "\n")
}

type pageLines struct {
	lines []string
	line  strings.Builder
}

func (t *pageLines) flush() {
	if s := strings.Join(strings.Fields(t.line.String()), " "); s != "" {
		t.lines = append(t.lines, s)
	}
	t.line.Reset()
}

func (t *pageLines) walk(n *html.Node) {
	block := false
	switch {
	case n.Type == html.TextNode:
		t.line.WriteString(n.Data)
	case n.Type == html.ElementNode && hidden(n):
		return
	case n.Type == html.ElementNode:
		block = blockTags[n.DataAtom] || headings[n.DataAtom] || n.DataAtom == atom.Br
	}
	if block {
		t.flush()
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		t.walk(c)
	}
	if block {
		t.flush()
	}
}

// hidden reports whether an element is not shown: an unseen tag, a closed
// dialog, the hidden attribute or an inline display:none.
func hidden(n *html.Node) bool {
	if unseen[n.DataAtom] {
		return true
	}
	open := false
	for _, a := range n.Attr {
		switch a.Key {
		case "hidden":
			return true
		case "open":
			open = true
		case "style":
			style := strings.ToLower(strings.ReplaceAll(a.Val, " ", ""))
			if strings.Contains(style, "display:none") || strings.Contains(style, "visibility:hidden") {
				return true
			}
		}
	}
	return n.DataAtom == atom.Dialog && !open
}
