package similar

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/lamurian/caddie/internal/document"
	"github.com/lamurian/caddie/internal/profile"
	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

// ErrNoSeed means no saved posting has that slug (exit code 5 in the CLI).
var ErrNoSeed = errors.New("no saved posting")

// Seed is the saved posting the others are compared with.
type Seed struct {
	Title    string   `json:"title"`
	Company  string   `json:"company"`
	Location string   `json:"location,omitempty"`
	Grade    string   `json:"grade,omitempty"`
	Level    string   `json:"level,omitempty"`
	Skills   []string `json:"skills"`

	url, source, workMode string
	file                  []byte // the posting file: its requirements name the skills
}

// ReadSeed reads <slug>.md from postings/, else applied/, else manual/.
func ReadSeed(l workspace.Layout, slug string) (Seed, error) {
	for _, dir := range []string{workspace.DirPostings, workspace.DirApplied, workspace.DirManual} {
		path := filepath.Join(l.Dir(dir), slug+".md")
		data, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return Seed{}, err
		}
		p, _, err := workspace.ParsePosting(path, data)
		if err != nil {
			return Seed{}, err
		}
		// The placeholder of an empty section is not a requirement.
		return newSeed(p, bytes.ReplaceAll(data, []byte("_Not stated in the posting._"), nil)), nil
	}
	return Seed{}, fmt.Errorf("%w: no %s.md in postings/, applied/ or manual/", ErrNoSeed, slug)
}

func newSeed(p workspace.Posting, data []byte) Seed {
	s := Seed{Title: p.Title, Company: p.Company, Location: p.Location, Grade: gradeOf(p.Title, p.Grade),
		Level: level(p.Title), Skills: []string{}, url: p.URL, source: p.Source, workMode: p.WorkMode, file: data}
	for _, k := range s.keywords("") {
		s.Skills = append(s.Skills, k.Text)
	}
	return s
}

// keywords reports which of the posting's requirement keywords text holds,
// as `caddie keywords` reads them.
func (s Seed) keywords(text string) []document.Keyword {
	return document.Keywords(s.file, []byte(text), profile.Profile{}).Keywords
}

// skillsIn lists the requirement keywords found in text.
func (s Seed) skillsIn(text string) []string {
	out := []string{}
	for _, k := range s.keywords(text) {
		if k.InDraft {
			out = append(out, k.Text)
		}
	}
	return out
}

// fill takes the location from the posting's own listing entry, when the
// saved page stated none.
func (s *Seed) fill(all []found, id string) {
	for _, f := range all {
		own := s.url != "" && urlKey(f.job.URL) == urlKey(s.url) || id != "" && f.job.ID == id
		if own && s.Location == "" {
			s.Location, s.workMode = f.job.Location, f.job.WorkMode
		}
	}
}

// id is the job ID of the saved posting's URL, or "" without one.
func (s Seed) id(portals []source.Portal) string {
	if s.url == "" {
		return ""
	}
	if _, id, ok := source.PortalFor(portals, s.url); ok {
		return id
	}
	return source.ID(s.url)
}
