package similar

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/config"
	"github.com/lamurian/caddie/internal/workspace"
)

const (
	ownListing  = "https://careers.example.org/api/jobs"
	ownJob      = "https://careers.example.org/job/"
	boardList   = "https://boards-api.greenhouse.io/v1/boards/globex/jobs?content=true"
	boardJob    = "https://boards-api.greenhouse.io/v1/boards/globex/jobs/"
	plainPage   = "<main><p>A fictional role.</p></main>"
	portalOfOrg = "name: Example Health Organization\nlisting_url: " + ownListing + "\njson_path: jobs\n" +
		"ats: bespoke\ndetail_url: " + ownJob + "{id}\n" +
		"fields: {id: id, title: title, location: location, deadline: deadline}\n"
	closedSite = "name: Initech\nlisting_url: https://initech.example.net/jobs\nats: bespoke\n" +
		"skip_reason: terms forbid it\nno_fetch: true\n"
)

// web answers each URL with its page; any other is a 404.
type web struct {
	pages map[string]string
	calls []string
}

func (w *web) Do(req *http.Request) (*http.Response, error) {
	u := req.URL.String()
	w.calls = append(w.calls, u)
	body, ok := w.pages[u]
	status := http.StatusOK
	if !ok {
		status = http.StatusNotFound
	}
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
}

// entry is one job of the fictional portal's or board's listing.
type entry struct{ id, title, location, deadline, url string }

func portalFeed(jobs ...entry) string {
	list := []map[string]string{}
	for _, j := range jobs {
		list = append(list, map[string]string{"id": j.id, "title": j.title, "location": j.location,
			"deadline": j.deadline})
	}
	return encode(map[string]any{"jobs": list})
}

func boardFeed(jobs ...entry) string {
	list := []map[string]any{}
	for _, j := range jobs {
		list = append(list, map[string]any{"id": json.Number(j.id), "title": j.title, "absolute_url": j.url,
			"company_name": "Globex", "location": map[string]string{"name": j.location}})
	}
	return encode(map[string]any{"jobs": list})
}

func encode(v any) string {
	data, _ := json.Marshal(v)
	return string(data)
}

func testLayout(t *testing.T) workspace.Layout {
	t.Helper()
	return workspace.Layout{Root: t.TempDir()}
}

func write(t *testing.T, l workspace.Layout, dir, name, content string) {
	t.Helper()
	if err := os.MkdirAll(l.Dir(dir), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(l.Dir(dir), name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func writeSeed(t *testing.T, l workspace.Layout, content string) {
	t.Helper()
	write(t, l, workspace.DirPostings, "seed.md", content)
}

// options is a workspace with a seed saved from the fictional portal and
// one Greenhouse board enabled.
func options(t *testing.T, w *web) Options {
	t.Helper()
	l := testLayout(t)
	write(t, l, workspace.DirPortals, "example.yml", portalOfOrg)
	write(t, l, workspace.DirPortals, "initech.yml", closedSite)
	writeSeed(t, l, "---\nslug: seed\ntitle: Data Officer (P-3)\ncompany: Example Health Organization\n"+
		"url: "+ownJob+"1\nsource: portal:example\nstatus: saved\n---\n\n## Requirements\n\n- Python\n")
	prefs := config.Preferences{Sources: config.Sources{Portals: []string{"example"},
		GreenhouseBoards: []string{"globex"}}}
	return Options{Layout: l, Prefs: prefs, Client: w, Today: "2026-10-28"}
}
