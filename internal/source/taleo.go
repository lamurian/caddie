package source

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// An Oracle Taleo job page is an empty form plus a script that fills it: the
// script lists element ids (`_hles`) and, in the same order, their values.
var (
	taleoIDs = regexp.MustCompile(`(\w+): \{\s*(?:_size: \d+,|_ctls: \[[^\]]*\],)\s*_hles: \[([^\]]*)\]`)
	taleoSet = regexp.MustCompile(`api\.fill(?:Interface|List)\('(\w+)', (?:'(\w+)', )?\[`)
	// jsString is the next string of a JavaScript array literal.
	jsString = regexp.MustCompile(`^\s*'((?:[^'\\]|\\.)*)'\s*,?`)
	jsEscape = regexp.MustCompile(`\\(.)`)
	percent  = regexp.MustCompile(`%[0-9A-Fa-f]{2}`)
)

// taleoHTML marks a value that is percent-encoded HTML.
const taleoHTML = "!*!"

// taleoPage fills a Taleo job page as its script would, without running it.
// body is the job's own part of the filled page; ok is false for any other
// page.
func taleoPage(doc string) (page, body string, ok bool) {
	values, container := taleoValues(doc)
	if len(values) == 0 {
		return "", "", false
	}
	root, err := html.Parse(strings.NewReader(doc))
	if err != nil {
		return "", "", false
	}
	var job *html.Node
	fillTaleo(root, values, container, &job)
	dropEmptyFields(root)
	if job == nil {
		return "", "", false
	}
	return renderNode(root), renderNode(job), true
}

// taleoValues maps element id to value, and names the job list's element.
func taleoValues(doc string) (map[string]string, string) {
	ids := map[string][]string{}
	for _, m := range taleoIDs.FindAllStringSubmatch(doc, -1) {
		for _, id := range strings.Split(m[2], ",") {
			ids[m[1]] = append(ids[m[1]], strings.Trim(id, "' "))
		}
	}
	values, container := map[string]string{}, ""
	for _, m := range taleoSet.FindAllStringSubmatchIndex(doc, -1) {
		form, list := doc[m[2]:m[3]], ""
		if m[4] >= 0 {
			list = doc[m[4]:m[5]]
			container = form + "." + list + "Container"
		}
		names := ids[firstNonEmpty(list, form)]
		for i, v := range jsStrings(doc[m[1]:]) {
			if i < len(names) && v != "" {
				values[form+"."+names[i]] = v
			}
		}
	}
	return values, container
}

func jsStrings(s string) []string {
	var out []string
	for m := jsString.FindStringSubmatch(s); m != nil; m = jsString.FindStringSubmatch(s) {
		out = append(out, m[1])
		s = s[len(m[0]):]
	}
	return out
}

func fillTaleo(n *html.Node, values map[string]string, container string, job **html.Node) {
	// Taleo puts some field labels in a heading, apart from their value.
	if n.DataAtom == atom.H2 && attr(n, "class") == "no-change-header-inline" {
		n.DataAtom, n.Data = atom.Span, "span"
	}
	id := attr(n, "id")
	if id != "" && id == container {
		*job = n
	}
	// An <input> takes no content: rendering one with children fails.
	if v, ok := values[id]; ok && n.DataAtom != atom.Input {
		setContent(n, v)
		return
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		fillTaleo(c, values, container, job)
	}
}

// dropEmptyFields removes the lines whose value is empty, which the script
// hides: a label alone would read as a heading.
func dropEmptyFields(n *html.Node) {
	for c := n.FirstChild; c != nil; {
		next := c.NextSibling
		if attr(c, "class") == "contentlinepanel" && emptyValue(c) {
			n.RemoveChild(c)
		} else {
			dropEmptyFields(c)
		}
		c = next
	}
}

// emptyValue reports a line with a value element that holds no text.
func emptyValue(line *html.Node) bool {
	for c := line.FirstChild; c != nil; c = c.NextSibling {
		if attr(c, "class") == "text" {
			return strings.TrimSpace(nodeText(c)) == ""
		}
	}
	return false
}

// setContent replaces an element's children with one value of the script.
func setContent(n *html.Node, value string) {
	for n.FirstChild != nil {
		n.RemoveChild(n.FirstChild)
	}
	encoded, isHTML := strings.CutPrefix(value, taleoHTML)
	if !isHTML {
		n.AppendChild(&html.Node{Type: html.TextNode, Data: jsEscape.ReplaceAllString(value, "$1")})
		return
	}
	decoded := percent.ReplaceAllStringFunc(encoded, func(x string) string {
		b, _ := strconv.ParseUint(x[1:], 16, 8)
		return string([]byte{byte(b)})
	})
	context := &html.Node{Type: html.ElementNode, DataAtom: atom.Div, Data: "div"}
	nodes, err := html.ParseFragment(strings.NewReader(jsEscape.ReplaceAllString(decoded, "$1")), context)
	if err != nil {
		return
	}
	for _, c := range nodes {
		n.AppendChild(c)
	}
}

func renderNode(n *html.Node) string {
	var b bytes.Buffer
	_ = html.Render(&b, n)
	return b.String()
}
