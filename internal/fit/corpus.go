package fit

import (
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/lamurian/caddie/internal/profile"
)

// minRun is how many contiguous words evidence needs, unless it is a
// complete history field.
const minRun = 3

// Corpus is what evidence may quote: history/ and the global answers.
type Corpus struct {
	history []string        // " word word " per field, bullet, paragraph or line
	fields  map[string]bool // complete short fields, as joined words
	answers []string
}

// NewCorpus reads the history directory, which must follow the history
// schema, and adds the values of the stored global answers.
func NewCorpus(historyDir string, answers []string) (*Corpus, error) {
	p, err := profile.Load(historyDir)
	if err != nil {
		return nil, err
	}
	c := &Corpus{fields: map[string]bool{}}
	c.addIdentity(p)
	for _, s := range p.Sections {
		for _, e := range s.Entries {
			c.addFields(e.Title, e.Organisation, e.Location)
			c.addFields(e.Bullets...)
		}
		for _, w := range s.Works {
			c.addFields(w.Title, w.Venue)
			c.addFields(w.Bullets...)
		}
	}
	for _, a := range answers {
		c.answers = append(c.answers, phrase(words(a)))
	}
	return c, c.addLines(historyDir)
}

func (c *Corpus) addIdentity(p profile.Profile) {
	id := p.Identity
	c.addFields(id.Nationality, id.Location)
	c.addFields(id.WorkAuthorization...)
	for _, l := range id.Languages {
		c.addFields(l.Name, l.Name+" "+l.Level)
	}
	c.addText(id.Name)
	for _, para := range strings.Split(strings.ReplaceAll(p.About, "\r", ""), "\n\n") {
		c.addText(para)
	}
}

// addLines adds the section files line by line, which covers what the
// parser rewrites, such as date ranges and author lists.
func (c *Corpus) addLines(dir string) error {
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return err
	}
	for _, f := range files {
		if name := filepath.Base(f); name == "README.md" || name == "about.md" {
			continue
		}
		data, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		for _, l := range strings.Split(string(data), "\n") {
			c.addText(l)
		}
	}
	return nil
}

func (c *Corpus) addText(s string) {
	if w := words(s); len(w) > 0 {
		c.history = append(c.history, phrase(w))
	}
}

func (c *Corpus) addFields(values ...string) {
	for _, v := range values {
		c.addText(v)
		if w := words(v); len(w) > 0 {
			c.fields[strings.Join(w, " ")] = true
		}
	}
}

// find reports where evidence occurs, or why it does not count.
func (c *Corpus) find(evidence string) (origin, reason string) {
	w := words(evidence)
	switch {
	case len(w) == 0:
		return "", "no evidence given"
	case len(w) < minRun:
		if c.fields[strings.Join(w, " ")] {
			return OriginHistory, ""
		}
		return "", "evidence is under 3 words and is not a complete history field"
	}
	p := phrase(w)
	if contains(c.history, p) {
		return OriginHistory, ""
	}
	if contains(c.answers, p) {
		return OriginAnswer, ""
	}
	return "", "evidence not found in history/ or the stored global answers"
}

func contains(texts []string, p string) bool {
	for _, t := range texts {
		if strings.Contains(t, p) {
			return true
		}
	}
	return false
}

func phrase(w []string) string { return " " + strings.Join(w, " ") + " " }

// folding makes typography and Markdown emphasis irrelevant to a match.
var folding = strings.NewReplacer("*", "", "`", "", "’", "'", "‘", "'",
	"“", `"`, "”", `"`, "–", " ", "—", " ")

// words lowercases s and splits it into words without edge punctuation;
// list markers, heading marks and lone dashes are not words.
func words(s string) []string {
	var out []string
	for _, f := range strings.Fields(folding.Replace(strings.ToLower(s))) {
		if strings.IndexFunc(f, isAlnum) < 0 {
			continue
		}
		out = append(out, strings.Trim(f, `.,;:!?'"()[]{}<>_~-`))
	}
	return out
}

func isAlnum(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
