package posting

import (
	"reflect"
	"slices"
	"testing"
)

func TestClassify(t *testing.T) {
	cases := map[string]int{
		"What we offer":           Perks,
		"Benefits & perks":        Perks,
		"What you'll bring":       Requirements,
		"Qualifications":          Requirements,
		"Nice to have":            Requirements,
		"Key responsibilities":    Responsibilities,
		"What you will do":        Responsibilities,
		"What You’ll Do":          Responsibilities,
		"Why Acme":                Perks,
		"About Acme":              Description,
		"Company profile? Maybe.": Description,
	}
	for heading, want := range cases {
		if got, _ := classify(heading); got != want {
			t.Errorf("classify(%q) = %s, want %s", heading, SectionNames[got], SectionNames[want])
		}
	}
}

func TestExtractMarkdown(t *testing.T) {
	s := Extract("<h1>Analyst</h1><p>Intro.</p><h2>Responsibilities</h2><ul><li>One</li><li># Two</li></ul>"+
		"<h2>About us</h2><p>We are fictional.</p>", "analyst")
	want := "## Description\n\nIntro.\n\n**About us**\n\nWe are fictional.\n\n" +
		"## Responsibilities\n\n- One\n- \\# Two\n\n" +
		"## Requirements\n\n" + notStated + "\n\n## Perks and benefits\n\n" + notStated + "\n\n"
	if got := s.Markdown(); got != want {
		t.Errorf("Markdown:\n%s\nwant:\n%s", got, want)
	}
	if got := s.Missing(); !reflect.DeepEqual(got, []string{"Requirements", "Perks and benefits"}) {
		t.Errorf("Missing = %v", got)
	}
}

// A heading that follows a section's heading with no text between starts its
// sub-headings; a section with headings only is missing.
func TestExtractSubHeadings(t *testing.T) {
	s := Extract(`<h2>Key accountabilities</h2><p><strong>Planning:</strong></p><p>Plan.</p>` +
		`<p><strong>Reporting:</strong></p><p>Report.</p><h2>Selection Criteria</h2><p>Essential:</p>` +
		`<p>A degree.</p><h2>Additional Information</h2><p>A test may follow.</p><h3>We offer</h3>`)
	if len(s[Responsibilities]) != 5 || len(s[Requirements]) != 3 || len(s[Description]) != 2 {
		t.Errorf("sections = %+v", s)
	}
	if got := s.Missing(); !slices.Equal(got, []string{"Perks and benefits"}) {
		t.Errorf("missing = %v", got)
	}
}
