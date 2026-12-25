package salary

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// goodScale is a fictional net scale with post adjustment.
const goodScale = `name: Example Agency
source: https://example.org/scale.pdf
effective: 2026-01-01
currency: USD
period: year
basis: net
applies_to: [professional]
excludes: [consultancy, individual-contractor]
entry_step: {step: 1, source: https://example.org/rule}
grades:
  P-2: {steps: [100, 110], gross_steps: [120, 135]}
  P-3: {steps: [200, 210, 220]}
post_adjustment:
  source: https://example.org/pa.pdf
  effective: 2026-06-01
  circular: EX/1
  stations: {Atlantis: 50.0, "Ruritania, Strelsau": 10.5, "Ruritania, Zenda": 12.0}
  aliases: {Poseidonis: Atlantis, Strelsau: "Ruritania, Strelsau"}
`

// rangeScale is a fictional gross scale with no steps.
const rangeScale = `name: Example Bank
source: https://example.org/bank.pdf
effective: 2026-01-01
currency: USD
period: year
basis: gross
applies_to: [staff]
grades:
  GF: {min: 100, mid: 150, max: 200}
`

const unavailableScale = `name: Example Fund
status: unavailable
checked: https://example.org/careers
checked_on: 2026-02-01
note: no scale is published
grades: {}
`

func writeScale(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "example.yml"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func load(t *testing.T, body string) *Scale {
	t.Helper()
	s, err := Load(writeScale(t, body), "example")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestLoadValid(t *testing.T) {
	for _, body := range []string{goodScale, rangeScale, unavailableScale} {
		if s := load(t, body); s.ID != "example" || s.Status == "" {
			t.Errorf("loaded %q with status %q", s.ID, s.Status)
		}
	}
}

func TestLoadRejects(t *testing.T) {
	cases := []struct{ name, base, old, new, want string }{
		{"unknown key", goodScale, "name:", "median: 5\nname:", "median"},
		{"no name", goodScale, "name: Example Agency", "note: x", "name is required"},
		{"status", goodScale, "currency:", "status: draft\ncurrency:", "status"},
		{"source", goodScale, "https://example.org/scale.pdf", "a friend", "source"},
		{"effective", goodScale, "2026-01-01", "January", "effective"},
		{"currency", goodScale, "currency: USD\n", "", "currency"},
		{"period", goodScale, "period: year", "period: week", "period"},
		{"basis", goodScale, "basis: net", "basis: both", "basis"},
		{"applies_to", goodScale, "applies_to: [professional]\n", "", "applies_to"},
		{"overlap", goodScale, "[professional]", "[consultancy]", "both"},
		{"no grades", rangeScale, "GF: {min: 100, mid: 150, max: 200}", "", "needs grades"},
		{"same grade", goodScale, "P-3:", "p 2:", "same"},
		{"descending", goodScale, "[200, 210, 220]", "[200, 190]", "ascending"},
		{"gross length", goodScale, "[120, 135]", "[120]", "gross_steps"},
		{"gross below net", goodScale, "[120, 135]", "[90, 135]", "below net"},
		{"steps and min", goodScale, "[200, 210, 220]", "[200], min: 1", "both steps"},
		{"min above max", rangeScale, "min: 100", "min: 300", "min below max"},
		{"entry unsourced", goodScale, ", source: https://example.org/rule", "", "entry_step"},
		{"entry too high", goodScale, "step: 1,", "step: 3,", "not a step"},
		{"gross with pa", goodScale, "basis: net", "basis: gross", "net scale"},
		{"pa source", goodScale, "https://example.org/pa.pdf", "x", "own source"},
		{"negative", goodScale, "Atlantis: 50.0", "Atlantis: -1", "negative"},
		{"bad alias", goodScale, "Poseidonis: Atlantis", "Poseidonis: Lemuria", "unknown station"},
		{"two station lists", goodScale, "  stations:", "  stations_file: x.yml\n  stations:", "both"},
		{"missing file", goodScale, "  stations: {Atlantis", "  stations_file: x.yml #", "missing"},
		{"file path", goodScale, "  stations: {Atlantis", "  stations_file: ../x.yml #", "beside"},
		{"unavailable page", unavailableScale, "checked: https", "note: http", ""},
		{"unavailable figures", unavailableScale, "grades: {}", "grades: {A: {min: 1, max: 2}}", "figures"},
		{"checked_on", unavailableScale, "2026-02-01", "lately", "checked_on"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			body := strings.Replace(c.base, c.old, c.new, 1)
			if c.name == "missing file" || c.name == "file path" {
				body = strings.Split(body, "  aliases:")[0]
			}
			_, err := Load(writeScale(t, body), "example")
			if !errors.Is(err, ErrBadScale) || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Load = %v, want ErrBadScale with %q", err, c.want)
			}
		})
	}
}

func TestLoadMissing(t *testing.T) {
	for _, id := range []string{"nothing", "../example", ""} {
		if _, err := Load(t.TempDir(), id); !errors.Is(err, ErrNoScale) {
			t.Errorf("Load(%q) = %v, want ErrNoScale", id, err)
		}
	}
}
