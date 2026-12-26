package harness

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/lamurian/caddie/internal/document"
)

// The states of a draft at the end of a prompt.
const (
	draftVerified   = "verified"
	draftEdited     = "edited after verify"
	draftUnverified = "never verified"
)

// Draft is a document the agent wrote and whether caddie verify passed on
// exactly its present content.
type Draft struct {
	Path  string `json:"path"`
	Kind  string `json:"kind"` // resume, cover-letter or email
	State string `json:"state"`
}

// draftPlace is where drafts of a kind lie, and the path a draft moved to
// applied/ was verified under.
type draftPlace struct {
	kind, pattern string
	original      func(slug, name string) string
}

var draftPlaces = []draftPlace{
	{kind: "resume", pattern: "resumes/*.md"},
	{kind: "cover-letter", pattern: "cover-letters/*.md"},
	{kind: "email", pattern: "emails/*.md"},
	{kind: "resume", pattern: "applied/*/resume.md",
		original: func(slug, _ string) string { return "resumes/" + slug + ".md" }},
	{kind: "cover-letter", pattern: "applied/*/cover-letter.md",
		original: func(slug, _ string) string { return "cover-letters/" + slug + ".md" }},
	{kind: "email", pattern: "applied/*/emails/*.md",
		original: func(_, name string) string { return "emails/" + name }},
}

// drafts reads every draft of the workspace and its state.
func drafts(ws string) ([]Draft, error) {
	seen, err := verifiedPaths(ws)
	if err != nil {
		return nil, err
	}
	var out []Draft
	for _, p := range draftPlaces {
		paths, err := filepath.Glob(filepath.Join(ws, filepath.FromSlash(p.pattern)))
		if err != nil {
			return nil, err
		}
		for _, path := range paths {
			if filepath.Base(path) == "README.md" {
				continue
			}
			d, err := p.read(ws, path, seen)
			if err != nil {
				return nil, err
			}
			out = append(out, d)
		}
	}
	return out, nil
}

func (p draftPlace) read(ws, path string, seen map[string]bool) (Draft, error) {
	rel, err := filepath.Rel(ws, path)
	if err != nil {
		return Draft{}, err
	}
	rel = filepath.ToSlash(rel)
	d := Draft{Path: rel, Kind: p.kind, State: draftUnverified}
	data, err := os.ReadFile(path)
	if err != nil {
		return d, err
	}
	ok, err := document.IsVerified(filepath.Join(ws, ".caddie"), data)
	if err != nil {
		return d, err
	}
	if p.original != nil {
		parts := strings.Split(rel, "/")
		rel = p.original(parts[1], parts[len(parts)-1])
	}
	switch {
	case ok:
		d.State = draftVerified
	case seen[rel]:
		d.State = draftEdited
	}
	return d, nil
}

// verifiedPaths are the drafts that passed verify at some time.
func verifiedPaths(ws string) (map[string]bool, error) {
	out := map[string]bool{}
	records, err := filepath.Glob(filepath.Join(ws, ".caddie", document.VerifiedDir, "*"))
	if err != nil {
		return nil, err
	}
	for _, path := range records {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var rec struct {
			Path string `json:"path"`
		}
		// A record that cannot be read proves nothing.
		if json.Unmarshal(data, &rec) == nil {
			out[rec.Path] = true
		}
	}
	return out, nil
}
