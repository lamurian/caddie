package source

import (
	"net/url"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Link is an <a> of a posting page, its URL made absolute.
type Link struct {
	URL, Text string
	// Body is set for a link in the posting's own text, not in the chrome
	// around it; Nav for one in the site's navigation.
	Body, Nav bool
}

var chromeName = regexp.MustCompile(`(?i)(?:^|[\s_-])(?:nav|navbar|navigation|menu|footer|header|` +
	`sidebar|breadcrumbs?|cookies?)(?:$|[\s_-])`)

// PageLinks lists the links of an HTML page or fragment in document order,
// resolved against base. With <main> or <article> only links inside them are
// in the body.
func PageLinks(doc, base string) []Link {
	if !strings.Contains(doc, "<") && strings.Contains(doc, "&lt;") {
		doc = html.UnescapeString(doc)
	}
	root, err := html.Parse(strings.NewReader(doc))
	u, uerr := url.Parse(base)
	if err != nil || uerr != nil {
		return nil
	}
	w := &linkWalker{base: u, hasMain: find(root, atom.Main) != nil || find(root, atom.Article) != nil}
	w.walk(root, place{body: !w.hasMain})
	return w.links
}

type place struct{ body, nav, chrome bool }

type linkWalker struct {
	base    *url.URL
	hasMain bool
	links   []Link
}

func (w *linkWalker) walk(n *html.Node, at place) {
	if n.Type == html.ElementNode {
		if n.DataAtom == atom.Script || n.DataAtom == atom.Style || n.DataAtom == atom.Template {
			return
		}
		at = w.enter(n, at)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		w.walk(c, at)
	}
}

// enter records n when it is a link and says where its children are.
func (w *linkWalker) enter(n *html.Node, at place) place {
	switch n.DataAtom {
	case atom.Base:
		if u, err := w.base.Parse(attr(n, "href")); err == nil {
			w.base = u
		}
	case atom.Main, atom.Article:
		at.body = true
	case atom.Nav:
		at.nav = true
	case atom.Header, atom.Footer, atom.Aside:
		at.chrome = true
	case atom.Div, atom.Ul, atom.Section:
		at.chrome = at.chrome || chromeName.MatchString(attr(n, "class")+" "+attr(n, "id"))
	case atom.A:
		w.add(n, at)
	}
	at.nav = at.nav || attr(n, "role") == "navigation"
	return at
}

func (w *linkWalker) add(n *html.Node, at place) {
	href := strings.TrimSpace(attr(n, "href"))
	if href == "" || strings.HasPrefix(href, "#") {
		return
	}
	u, err := w.base.Parse(href)
	if err != nil {
		return
	}
	text := strings.Join(strings.Fields(nodeText(n)), " ")
	text = firstNonEmpty(text, attr(n, "aria-label"), attr(n, "title"))
	w.links = append(w.links, Link{URL: u.String(), Text: text, Body: at.body && !at.chrome, Nav: at.nav})
}

// find returns the first element of kind a under n, or nil.
func find(n *html.Node, a atom.Atom) *html.Node {
	if n.Type == html.ElementNode && n.DataAtom == a {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if f := find(c, a); f != nil {
			return f
		}
	}
	return nil
}

// minMain is how many words <main> or <article> must hold to stand for the
// page.
const minMain = 20

// MainText is the visible text of a page's <main> or <article>, one block
// per line, without headers, footers and cookie notices; the whole page's
// text when neither says enough.
func MainText(doc string) string {
	root, err := html.Parse(strings.NewReader(doc))
	if err != nil {
		return ""
	}
	strip(root)
	for _, a := range []atom.Atom{atom.Main, atom.Article} {
		if n := find(root, a); n != nil {
			t := &pageLines{}
			t.walk(n)
			t.flush()
			if text := strings.Join(t.lines, "\n"); len(strings.Fields(text)) >= minMain {
				return text
			}
		}
	}
	t := &pageLines{}
	t.walk(root)
	t.flush()
	return strings.Join(t.lines, "\n")
}

// strip removes the elements around a page's content.
func strip(n *html.Node) {
	for c := n.FirstChild; c != nil; {
		next := c.NextSibling
		around := c.Type == html.ElementNode && (slices.Contains([]atom.Atom{atom.Header, atom.Footer}, c.DataAtom) ||
			c.DataAtom == atom.Div && strings.Contains(strings.ToLower(attr(c, "class")+attr(c, "id")), "cookie"))
		if around {
			n.RemoveChild(c)
		} else {
			strip(c)
		}
		c = next
	}
}
