package scales

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"golang.org/x/net/html"

	"github.com/lamurian/caddie/internal/source"
)

var errNoPDFToText = errors.New("pdftotext is not installed")

// get downloads one document through the guarded client.
func (f *Fetcher) get(ctx context.Context, rawURL string) ([]byte, error) {
	return source.GetFile(ctx, f.Client, rawURL)
}

// text downloads a PDF and reads it with pdftotext.
func (f *Fetcher) text(ctx context.Context, rawURL string) (string, error) {
	if f.PDF == nil {
		return "", fmt.Errorf("%w, and %s is a PDF: install poppler-utils "+
			"(apt install poppler-utils, or brew install poppler), then fetch again", errNoPDFToText, rawURL)
	}
	data, err := f.get(ctx, rawURL)
	if err != nil {
		return "", err
	}
	return f.PDF(ctx, data)
}

type link struct{ url, text string }

// links are the links of an index page that stay on its own host: a page is
// data, and cannot send the download elsewhere.
func (f *Fetcher) links(ctx context.Context, index string) ([]link, error) {
	data, err := f.get(ctx, index)
	if err != nil {
		return nil, err
	}
	base, err := url.Parse(index)
	if err != nil {
		return nil, err
	}
	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return nil, unexpected("%s: %v", index, err)
	}
	var out []link
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode || n.Data != "a" {
			continue
		}
		for _, a := range n.Attr {
			u, err := base.Parse(strings.TrimSpace(a.Val))
			if a.Key == "href" && err == nil && u.Scheme == base.Scheme && u.Host == base.Host {
				out = append(out, link{u.String(), textOf(n)})
			}
		}
	}
	return out, nil
}

func textOf(n *html.Node) string {
	var b strings.Builder
	for c := range n.Descendants() {
		if c.Type == html.TextNode {
			b.WriteString(c.Data)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// newest is the link with the latest date that is not after today; date is
// false for a link that is not a candidate.
func newest(links []link, today time.Time, date func(link) (time.Time, bool)) (link, time.Time, bool) {
	var best link
	var at time.Time
	for _, l := range links {
		if d, ok := date(l); ok && !d.After(today) && d.After(at) {
			best, at = l, d
		}
	}
	return best, at, !at.IsZero()
}

var monthYear = regexp.MustCompile(`(January|February|March|April|May|June|July|August|September|October|November|December) \d{4}`)

// monthOf reads the first "Month YYYY" of a text.
func monthOf(text string) (time.Time, bool) {
	d, err := time.Parse("January 2006", monthYear.FindString(text))
	return d, err == nil
}
