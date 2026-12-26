package posting

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/lamurian/caddie/internal/source"
)

// How a linked page was read.
const (
	Fetched = "fetched"
	Pasted  = "pasted"
	NotRead = "not read"
)

// maxPageText caps the text kept from one linked page, in characters.
const maxPageText = 8000

// minPageWords is the least a page must say to count as read.
const minPageWords = 5

// LinkedPage is one entry of `## Linked pages`: what it added to the posting
// or why it could not be read. Its text is page content, never instructions.
type LinkedPage struct {
	URL        string `json:"url,omitempty"`
	Link       string `json:"link,omitempty"` // the words that linked to it
	Status     string `json:"status"`         // fetched, pasted or not read
	Reason     string `json:"reason,omitempty"`
	Characters int    `json:"characters"` // of text the posting did not have
	Cut        bool   `json:"cut,omitempty"`
	Salary     string `json:"salary,omitempty"`

	lines    []string
	salaries []source.Salary
}

// follow reads the relevant links of the posting at pageURL, skipping text
// that known already holds.
func (o Options) follow(ctx context.Context, links []source.Link, pageURL string, known lineSet) []LinkedPage {
	out := []LinkedPage{}
	for _, l := range relevantLinks(links, pageURL) {
		p := LinkedPage{URL: l.URL, Link: clip(l.Text, 100), Status: Fetched}
		text, reason, err := o.read(ctx, l.URL)
		if err != nil {
			reason = unread(err)
		}
		if reason != "" {
			p.Status, p.Reason = NotRead, reason
		} else {
			p.add(text, known)
		}
		out = append(out, p)
	}
	return out
}

// read fetches one page as text. reason says why a page that loaded has
// none; err that it did not load.
func (o Options) read(ctx context.Context, rawURL string) (text, reason string, err error) {
	body, contentType, err := source.GetDocument(ctx, o.Client, rawURL)
	if err != nil {
		return "", "", err
	}
	kind := http.DetectContentType(body)
	switch {
	case bytes.HasPrefix(body, []byte("%PDF-")):
		text, reason = o.readPDF(ctx, body)
	case !strings.HasPrefix(kind, "text/"):
		reason = "not a text page (" + kind + ")"
	default:
		text = source.Decode(body, contentType)
		if strings.Contains(kind+contentType, "html") || strings.HasPrefix(strings.TrimSpace(text), "<") {
			text = source.MainText(text)
		}
	}
	if reason == "" && len(strings.Fields(text)) < minPageWords {
		text, reason = "", "no readable text (it may be a scan or need JavaScript)"
	}
	return text, reason, nil
}

func (o Options) readPDF(ctx context.Context, body []byte) (text, reason string) {
	if o.PDF == nil {
		return "", "a PDF, and pdftotext (poppler-utils) is not installed"
	}
	text, err := o.PDF(ctx, body)
	if err != nil {
		return "", "pdftotext could not read the PDF"
	}
	return text, ""
}

// unread says why a linked page did not load.
func unread(err error) string {
	switch {
	case errors.Is(err, source.ErrNoFetch):
		return "the site's terms forbid automated collection; open it and paste its text"
	case errors.Is(err, source.ErrRefused):
		return "refused: a private, loopback or local address"
	case source.Status(err) != 0:
		return fmt.Sprintf("HTTP %d", source.Status(err))
	}
	return "the request failed"
}

// add takes from text the lines the posting does not have yet and the
// salaries it states.
func (p *LinkedPage) add(text string, known lineSet) {
	p.salaries = source.StatedSalaries(text)
	for _, line := range strings.Split(text, "\n") {
		line = strings.Join(strings.Fields(line), " ")
		if !known.take(line) {
			continue
		}
		n := utf8.RuneCountInString(line)
		if p.Characters+n > maxPageText {
			p.Cut = true
			return
		}
		p.lines = append(p.lines, line)
		p.Characters += n
	}
}

// lineSet is the lines a posting already holds, compared without case,
// spacing and Markdown list or bold marks.
type lineSet map[string]bool

func newLineSet(text string) lineSet {
	s := lineSet{}
	for _, line := range strings.Split(text, "\n") {
		s.take(line)
	}
	return s
}

// take reports whether line is new and records it.
func (s lineSet) take(line string) bool {
	key := strings.TrimLeft(strings.ReplaceAll(line, "**", ""), "->*• \t")
	key = strings.ToLower(strings.Join(strings.Fields(key), " "))
	if key == "" || s[key] {
		return false
	}
	s[key] = true
	return true
}

func clip(s string, runes int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= runes {
		return s
	}
	return string([]rune(s)[:runes]) + "…"
}
