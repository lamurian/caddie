package setup

import (
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/profile"
)

func TestAboutRoundTrip(t *testing.T) {
	v, err := FromJSON(For(Questions(nil), FileAbout), map[string]any{
		"about.name": "Mira: Example", "about.location": "Utrecht, NL", "about.nationality": "NO",
		"about.work_authorization": []any{"NL", "EU"},
		"about.languages":          "English (C2), Bahasa Indonesia (native), Dutch",
		"about.links":              []any{"https://github.com/example", "https://www.example.org/me"},
		"about.summary":            "First line.\n\nSecond paragraph.",
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := About(v)
	if err != nil {
		t.Fatal(err)
	}
	id, about, err := profile.ParseAbout("about.md", data)
	want := profile.Identity{
		Name: "Mira: Example", Location: "Utrecht, NL", Nationality: "NO", WorkAuthorization: []string{"NL", "EU"},
		Links:     map[string]string{"github": "https://github.com/example", "example.org": "https://www.example.org/me"},
		Languages: []profile.Language{{Name: "English", Level: "C2"}, {Name: "Bahasa Indonesia", Level: "native"}, {Name: "Dutch"}},
	}
	if err != nil || !reflect.DeepEqual(id, want) || about != "First line.\n\nSecond paragraph." {
		t.Errorf("got %+v, %q, %v\n%s", id, about, err, data)
	}
}

func TestAboutBadAnswers(t *testing.T) {
	for _, extra := range []map[string]any{
		{"about.name": ""}, {"about.summary": " "},
		{"about.languages": "English (C2"}, {"about.links": "github.com/example"},
	} {
		in := map[string]any{"about.name": "M", "about.summary": "S"}
		for k, val := range extra {
			in[k] = val
		}
		if _, err := FromJSON(For(Questions(nil), FileAbout), in); !errors.Is(err, ErrAnswer) {
			t.Errorf("%v: got %v", extra, err)
		}
	}
	twice := Values{"about.name": "M", "about.summary": "S",
		"about.links": []string{"https://github.com/a", "https://github.com/b"}}
	if _, err := About(twice); !errors.Is(err, ErrAnswer) {
		t.Errorf("two github links: %v", err)
	}
}

func TestCheckAbout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "about.md")
	if err := CheckAbout(path); !errors.Is(err, ErrMissing) {
		t.Errorf("missing: %v", err)
	}
	if err := Write(path, []byte("---\nlocation: X\n---\n")); err != nil {
		t.Fatal(err)
	}
	if err := CheckAbout(path); !errors.Is(err, profile.ErrMalformed) {
		t.Errorf("malformed: %v", err)
	}
}

// The first chat asks only the core questions; the rest must have a usable
// default, so leaving them out never fails.
func TestCoreQuestions(t *testing.T) {
	var core []string
	for _, q := range Questions(portals) {
		if q.Core {
			core = append(core, strings.TrimPrefix(q.ID, "about."))
		} else if q.Required {
			t.Errorf("%s: required but not asked in the first chat", q.ID)
		}
	}
	want := []string{"name", "location", "nationality", "work_authorization", "languages", "links", "summary",
		"contact.email", "contact.phone", "salary.currency", "salary.minimum", "locations.preferred",
		"visa.sponsorship", "family.needs", "career.direction"}
	if !reflect.DeepEqual(core, want) {
		t.Errorf("core = %v", core)
	}
}
