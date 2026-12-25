package finding

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html/charset"

	"github.com/lamurian/caddie/internal/source"
)

const (
	userAgent = "caddie (+https://github.com/lamurian/caddie)"
	maxBody   = 8 << 20
)

// pageText fetches a source and returns its visible text. unreadable says
// why there is none to check against; only a refused address is an error.
func pageText(ctx context.Context, c source.Doer, rawURL string) (text, unreadable string, err error) {
	g := newGuard(c)
	if err := g.check(ctx, rawURL); err != nil {
		return "", "", err
	}
	body, contentType, err := get(ctx, g.client, rawURL)
	if g.refused != nil { // a redirect led to a private address
		return "", "", g.refused
	}
	if err != nil {
		return "", err.Error(), nil
	}
	if kind := http.DetectContentType(body); !strings.HasPrefix(kind, "text/") {
		return "", "not a text page (" + kind + ")", nil
	}
	text = source.Text(decode(body, contentType))
	if words(text) < minQuoteWords {
		return "", "the page has no readable text (it may need JavaScript)", nil
	}
	return text, "", nil
}

func get(ctx context.Context, c source.Doer, rawURL string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, "", errors.New("the URL cannot be requested")
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,text/plain;q=0.8")
	resp, err := c.Do(req)
	if err != nil {
		return nil, "", errors.New("the request failed")
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return nil, "", errors.New("the response was cut off")
	}
	return body, resp.Header.Get("Content-Type"), nil
}

// decode returns the page as UTF-8, converting older encodings.
func decode(body []byte, contentType string) string {
	if utf8.Valid(body) {
		return string(body)
	}
	r, err := charset.NewReader(strings.NewReader(string(body)), contentType)
	if err != nil {
		return string(body)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		return string(body)
	}
	return string(out)
}
