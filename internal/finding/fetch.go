package finding

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/lamurian/caddie/internal/source"
)

const (
	userAgent = "caddie (+https://github.com/lamurian/caddie)"
	maxBody   = 8 << 20
)

// pageText fetches a source and returns its visible text. unreadable says
// why there is none to check against; only a refused URL is an error.
func pageText(ctx context.Context, c source.Doer, rawURL string) (text, unreadable string, err error) {
	body, contentType, err := get(ctx, c, rawURL)
	if errors.Is(err, ErrNoFetch) {
		return "", "", fmt.Errorf("%w; nothing stored; read the page yourself and paste what you need", err)
	}
	if errors.Is(err, ErrRefused) {
		return "", "", err
	}
	if err != nil {
		return "", err.Error(), nil
	}
	if kind := http.DetectContentType(body); !strings.HasPrefix(kind, "text/") {
		return "", "not a text page (" + kind + ")", nil
	}
	text = source.Text(source.Decode(body, contentType))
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
		return nil, "", requestError(err)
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

// requestError keeps a refusal by the guard and hides the rest.
func requestError(err error) error {
	for _, refusal := range []error{ErrRefused, ErrNoFetch} {
		if errors.Is(err, refusal) {
			var ue *url.Error
			if errors.As(err, &ue) {
				return ue.Err
			}
			return err
		}
	}
	return errors.New("the request failed")
}
