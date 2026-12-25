package paydata

import (
	"context"
	"encoding/json"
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
	maxBody   = 8 << 20 // bytes read from any one response
)

// getJSON decodes a 200 response into v. Errors wrap source.ErrFetch, name
// the URL without its query and have every secret blanked.
func getJSON(ctx context.Context, c source.Doer, rawURL string, v any, secrets ...string) error {
	public, _, _ := strings.Cut(rawURL, "?")
	fail := func(err error) error {
		msg := err.Error()
		for _, s := range secrets {
			msg = strings.ReplaceAll(msg, url.QueryEscape(s), "***")
			msg = strings.ReplaceAll(msg, s, "***")
		}
		return fmt.Errorf("%w: %s: %s", source.ErrFetch, public, msg)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return fail(errors.New("invalid request"))
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return fail(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fail(fmt.Errorf("HTTP %d", resp.StatusCode))
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return fail(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fail(fmt.Errorf("unexpected response: %v", err))
	}
	return nil
}
