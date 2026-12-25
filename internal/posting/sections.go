package posting

import (
	"regexp"
	"slices"
	"strings"

	"github.com/lamurian/caddie/internal/source"
)

// Section indexes, in the order they appear in postings/<slug>.md.
const (
	Description = iota
	Responsibilities
	Requirements
	Perks
	numSections
)

// SectionNames are the `##` headings of PRD §12.3.
var SectionNames = [numSections]string{"Description", "Responsibilities", "Requirements", "Perks and benefits"}

// Sections holds the blocks of a description, sorted into the four sections.
type Sections [numSections][]source.Block

// cues map heading text to a section. They are checked in this order, so
// "What we offer" is a perk before "you will" makes it a responsibility.
var cues = []struct {
	section int
	words   []string
}{
	{Perks, []string{"perk", "benefit", "we offer", "what we give", "compensation", "remunerat", "why ",
		"what's in it for you", "package", "rewards"}},
	{Requirements, []string{"requirement", "qualification", "bring", "you have", "who you are",
		"about you", "your profile", "the profile", "candidate profile", "skills", "experience", "must have",
		"nice to have", "looking for", "ideal candidate", "competenc", "education",
		"selection criteria", "language", "you will need", "you'll need"}},
	{Responsibilities, []string{"responsibilit", "what you'll do", "what you will do", "you will", "your role", "in this role", "duties", "tasks", "day to day", "day-to-day",
		"your impact", "your mission", "key accountabilities", "what you'll be doing", "work to be performed"}},
	// These end a section, so a sub-heading does not swallow them.
	{Description, []string{"about ", "additional information", "background", "how to apply",
		"application process", "special notice", "assessment", "culture attributes", "overview", "purpose"}},
}

// qualifiers split a list of requirements; alone they are headings of it.
var qualifiers = []string{"essential", "desirable"}

// plainHeadings are headings some pages write as an ordinary paragraph.
var plainHeadings = []string{"description", "responsibilities", "qualifications", "required qualifications",
	"requirements", "selection criteria", "competencies", "education", "work experience", "languages",
	"essential", "desirable"}

// classify returns the section a heading starts, if it names one.
func classify(heading string) (int, bool) {
	h := strings.ReplaceAll(strings.ToLower(heading), "’", "'")
	if slices.Contains(qualifiers, strings.TrimSpace(h)) {
		return Requirements, true
	}
	for _, c := range cues {
		for _, w := range c.words {
			if strings.Contains(h, w) {
				return c.section, true
			}
		}
	}
	return Description, false
}

// numbered matches a heading that starts with a list number.
var numbered = regexp.MustCompile(`^\d{1,2}[.)]`)

// typedBullet matches a list marker written as text, keeping the capital
// of "-Experience". A dash otherwise counts only before a space, so
// "-5 degrees" keeps its sign.
var typedBullet = regexp.MustCompile(`^(?:[·•●○▪■◦‣➢✓\x{F0A7}\x{F0B7}]\s*|[-–—*]\s+|[-–—](\p{Lu}))`)

// listed turns a line that starts with a typed bullet into a list item.
func listed(b source.Block) source.Block {
	if rest := typedBullet.ReplaceAllString(b.Text, "$1"); rest != "" && rest != b.Text {
		return source.Block{Kind: source.Item, Text: rest}
	}
	return b
}

// Extract sorts description HTML into sections (ADR 0017). Text before the
// first recognised heading, and after any heading no cue matches, belongs
// to Description; but a heading with no text between it and a section's
// heading starts that section's sub-headings (ADR 0040). A heading that
// repeats a job title is dropped.
func Extract(descHTML string, titles ...string) Sections {
	var s Sections
	o := outline{}
	for _, b := range source.Blocks(descHTML) {
		b = listed(b)
		if b.Kind == source.Para && slices.Contains(plainHeadings, strings.ToLower(b.Text)) {
			b.Kind = source.Heading
		}
		if b.Kind != source.Heading {
			s[o.cur] = append(s[o.cur], b)
			o.opened = false
			continue
		}
		if isTitle(b.Text, titles) {
			continue
		}
		o.heading(b.Text)
		if !strings.EqualFold(b.Text, SectionNames[o.cur]) {
			s[o.cur] = append(s[o.cur], b)
		}
	}
	return s
}

// outline is where Extract is in a description's headings.
type outline struct {
	cur    int
	opened bool // a section's heading was read and no text since
	sub    bool // in the section's sub-headings
}

func (o *outline) heading(text string) {
	// A numbered sub-heading stays put whatever words it holds.
	if o.sub && numbered.MatchString(text) {
		return
	}
	next, known := classify(text)
	switch {
	case known:
		o.cur, o.sub, o.opened = next, false, next != Description
	case o.sub || o.opened:
		o.sub = true
	default:
		o.cur = Description
	}
}

func isTitle(heading string, titles []string) bool {
	for _, t := range titles {
		if strings.EqualFold(heading, t) {
			return true
		}
	}
	return false
}

// Missing lists the sections with no text: none at all, or only headings.
func (s Sections) Missing() []string {
	out := []string{}
	for i, blocks := range s {
		if !slices.ContainsFunc(blocks, func(b source.Block) bool { return b.Kind != source.Heading }) {
			out = append(out, SectionNames[i])
		}
	}
	return out
}

// notStated fills a section the posting has no text for.
const notStated = "_Not stated in the posting._"

// Markdown renders the four sections. Original sub-headings become bold
// lines; list items stay list items.
func (s Sections) Markdown() string {
	var b strings.Builder
	for i, blocks := range s {
		b.WriteString("## " + SectionNames[i] + "\n\n")
		if len(blocks) == 0 {
			b.WriteString(notStated + "\n\n")
			continue
		}
		b.WriteString(renderBlocks(blocks))
	}
	return b.String()
}

func renderBlocks(blocks []source.Block) string {
	var b strings.Builder
	for i, bl := range blocks {
		next := source.Para
		if i+1 < len(blocks) {
			next = blocks[i+1].Kind
		}
		switch bl.Kind {
		case source.Heading:
			b.WriteString("**" + bl.Text + "**\n\n")
		case source.Item:
			b.WriteString("- " + escape(bl.Text) + "\n")
			if next != source.Item {
				b.WriteString("\n")
			}
		default:
			b.WriteString(escape(bl.Text) + "\n\n")
		}
	}
	return b.String()
}

// escape keeps page text from turning into Markdown headings or fences.
func escape(s string) string {
	if strings.HasPrefix(s, "#") || strings.HasPrefix(s, "---") {
		return `\` + s
	}
	return s
}
