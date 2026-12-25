package finding

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const head = "---\ncompany: Fictional Health Organization\nupdated: 2026-12-25\n---\n"

func itemLines(checked, status string) string {
	return "- A fact.\n  - source: https://fho.example.org/\n  - quote: \"five words from the page\"\n" +
		"  - dated: 2026-01-01 · checked: " + checked + " · status: " + status + "\n"
}

func write(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fho.md")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadStaleness(t *testing.T) {
	// Days before 2026-12-25: 30 is 2026-11-25, 180 is 2026-06-28.
	cases := []struct {
		section, checked, stored string
		want                     Status
		quoteChecked             bool
	}{
		{"News", "2026-11-25", "checked", Checked, true},
		{"News", "2026-11-24", "checked", Stale, true},
		{"Hiring", "2026-11-24", "unchecked", Stale, false},
		{"Funding", "2026-06-28", "checked", Checked, true},
		{"Funding", "2026-06-27", "checked", Stale, true},
		{"Stability", "2026-11-24", "unchecked", Unchecked, false},
		{"Structure", "2026-06-27", "checked", Stale, true},
	}
	for _, c := range cases {
		f, err := Load(write(t, head+"## "+c.section+"\n"+itemLines(c.checked, c.stored)), day)
		if err != nil {
			t.Fatal(err)
		}
		got := f.Items[Kind(strings.ToLower(c.section))]
		if len(got) != 1 || got[0].Status != c.want || got[0].QuoteChecked != c.quoteChecked {
			t.Errorf("%s checked %s %s: got %+v, want %s", c.section, c.checked, c.stored, got, c.want)
		}
	}
}

func TestLoadMissingFile(t *testing.T) {
	f, err := Load(filepath.Join(t.TempDir(), "none.md"), day)
	if err != nil || len(f.Missing()) != len(Kinds) || f.Items[News] == nil {
		t.Errorf("got %+v, %v", f, err)
	}
}

func TestLoadMalformed(t *testing.T) {
	item := itemLines("2026-12-01", "checked")
	cases := map[string]struct{ content, want string }{
		"no frontmatter": {"## News\n", ":1: want a --- frontmatter block"},
		"unclosed":       {"---\ncompany: A\n", ":1: the frontmatter is not closed"},
		"no company":     {"---\nupdated: 2026-01-01\n---\n", ":2: frontmatter"},
		"section":        {head + "## Gossip\n", `:5: unknown section "Gossip"`},
		"no section":     {head + item, ":5: a finding before"},
		"prose":          {head + "## News\nsome notes\n", ":6: unexpected line"},
		"key":            {head + "## News\n- A.\n  - note: x\n", `:7: unknown key "note"`},
		"quote":          {head + "## News\n- A.\n  - quote: bare\n", ":7: quote must be wrapped"},
		"date":           {head + "## News\n" + itemLines("yesterday", "checked"), ":9: checked: want YYYY-MM-DD"},
		"status":         {head + "## News\n" + itemLines("2026-12-01", "maybe"), ":9: status:"},
		"incomplete":     {head + "## News\n- A.\n## Hiring\n", ":6: a finding needs"},
	}
	for name, c := range cases {
		path := write(t, c.content)
		_, err := Load(path, day)
		if !errors.Is(err, ErrMalformed) || !strings.Contains(err.Error(), path+c.want) {
			t.Errorf("%s: got %v, want %q", name, err, c.want)
		}
	}
}
