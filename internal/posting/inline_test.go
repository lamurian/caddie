package posting

import (
	"strings"
	"testing"
)

// duties is the Responsibilities part of a description of these paragraphs.
func duties(paragraphs ...string) string {
	html := "<h2>Responsibilities</h2><p>" + strings.Join(paragraphs, "</p><p>") + "</p>"
	s := Extract(html)
	return renderBlocks(s[Responsibilities])
}

// Lists written inside one paragraph, or as numbered paragraphs, are lists.
func TestExtractInlineLists(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		want string
	}{
		{"bullets in a paragraph", []string{".Within delegated authority, the incumbent will: Core Profile " +
			"• Provides information and analysis. • Contributes to a shared understanding."},
			"Within delegated authority, the incumbent will: Core Profile\n\n" +
				"- Provides information and analysis.\n- Contributes to a shared understanding.\n\n"},
		{"squares and dots", []string{"Duties: ▪ Plan the work ▪ Run it", "You will. · Plan it · Run it"},
			"Duties:\n\n- Plan the work\n- Run it\n\nYou will.\n\n- Plan it\n- Run it\n\n"},
		{"a paragraph that starts with one", []string{"• Python • Go • SQL"}, "- Python\n- Go\n- SQL\n\n"},
		{"numbered paragraphs", []string{"You will:", "1.Provides leadership.", "2. Develops policy.",
			"3)Manages the team."}, "**You will**\n\n- Provides leadership.\n- Develops policy.\n- Manages the team.\n\n"},
	}
	for _, c := range cases {
		if got := duties(c.in...); got != c.want {
			t.Errorf("%s:\n%q\nwant:\n%q", c.name, got, c.want)
		}
	}
}

// The same signs as punctuation or arithmetic stay as written.
func TestExtractKeepsSigns(t *testing.T) {
	for _, text := range []string{
		"Full-time • Remote • Berlin",
		"The area is 3 · 4 · 5 metres in all.",
		"We use a · b and also c · d in our models.",
		"Press • to add one bullet to a list.",
		"The col·legi and the pa·rallel groups.",
		".NET developers build our tools.",
		"1. Only one numbered line.",
		"2026. A year of change for us.",
	} {
		if got := duties(text); got != text+"\n\n" {
			t.Errorf("%q became %q", text, got)
		}
	}
}
