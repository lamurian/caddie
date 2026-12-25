package paydata

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const fixtures = "../../testdata/paydata"

// fakeDoer answers by the first route whose key the URL contains. A route is
// a fixture file, "!500" (that status), "!err" (a transport error that
// repeats the URL) or a JSON body.
type fakeDoer struct {
	t      *testing.T
	routes map[string]string
	calls  []string
}

func (f *fakeDoer) Do(req *http.Request) (*http.Response, error) {
	u := req.URL.String()
	f.calls = append(f.calls, u)
	for part, route := range f.routes {
		if strings.Contains(u, part) {
			return f.answer(u, route)
		}
	}
	return reply(http.StatusNotFound, nil), nil
}

func (f *fakeDoer) answer(u, route string) (*http.Response, error) {
	switch {
	case route == "!err":
		return nil, errors.New("dial " + u + ": connection refused")
	case route == "!500":
		return reply(http.StatusInternalServerError, []byte(u)), nil
	case !strings.HasSuffix(route, ".json"):
		return reply(http.StatusOK, []byte(route)), nil
	}
	data, err := os.ReadFile(filepath.Join(fixtures, route))
	if err != nil {
		f.t.Fatal(err)
	}
	return reply(http.StatusOK, data), nil
}

func reply(status int, body []byte) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(bytes.NewReader(body))}
}

func newFake(t *testing.T, routes map[string]string) *fakeDoer {
	return &fakeDoer{t: t, routes: routes}
}

func fixedNow() time.Time { return time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC) }

// num prints an optional number so tests can tell absent from zero.
func num(p *float64) any {
	if p == nil {
		return "absent"
	}
	return *p
}
