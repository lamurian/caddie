package setup

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/lamurian/caddie/internal/profile"
)

// aboutQuestions ask who the user is: they fill history/about.md, which is
// git-ignored and so missing from every fresh clone (ADR 0044).
func aboutQuestions() []Question {
	a := func(key, prompt string, k Kind) Question {
		return Question{ID: FileAbout + "." + key, File: FileAbout, Prompt: prompt, Kind: k, Core: true}
	}
	name := a("name", "Your full name, as it should appear on a CV", KindText)
	summary := a("summary", "A short summary of who you are professionally, for the top of a CV", KindText)
	name.Required, summary.Required = true, true
	languages := a("languages", "Languages you speak, with levels, e.g. English (C2), Dutch (B1)", KindList)
	languages.check = func(s string) error { _, err := parseLanguage(s); return err }
	links := a("links", "Links for your CV, e.g. https://github.com/you, ORCID, Google Scholar (empty: none)", KindList)
	links.check = func(s string) error { _, err := linkLabel(s); return err }
	return []Question{
		name,
		a("location", "Where you live now (city, country)", KindText),
		a("nationality", "Nationality (country code, e.g. NL)", KindText),
		a("work_authorization", "Countries or regions where you may already work (codes, e.g. NL, EU)", KindList),
		languages, links, summary,
	}
}

// About renders history/about.md from v and checks it with the parser
// every command uses.
func About(v Values) ([]byte, error) {
	text := func(key string) string { s, _ := v[FileAbout+"."+key].(string); return s }
	list := func(key string) []string { l, _ := v[FileAbout+"."+key].([]string); return l }
	id := profile.Identity{
		Name: text("name"), Nationality: text("nationality"), Location: text("location"),
		WorkAuthorization: list("work_authorization"), Links: map[string]string{},
	}
	for _, s := range list("languages") {
		l, err := parseLanguage(s)
		if err != nil {
			return nil, err
		}
		id.Languages = append(id.Languages, l)
	}
	for _, s := range list("links") {
		label, err := linkLabel(s)
		if err != nil {
			return nil, err
		}
		if _, taken := id.Links[label]; taken {
			return nil, fmt.Errorf("%w: about.links: two links to %s", ErrAnswer, label)
		}
		id.Links[label] = s
	}
	front, err := yaml.Marshal(id)
	if err != nil {
		return nil, err
	}
	out := []byte("---\n" + string(front) + "---\n\n## About\n\n" + strings.TrimSpace(text("summary")) + "\n")
	if _, _, err := profile.ParseAbout("about.md", out); err != nil {
		return nil, err
	}
	return out, nil
}

var languageRe = regexp.MustCompile(`^([^()]+?)\s*(?:\(([^()]+)\))?$`)

// parseLanguage reads "English (C2)"; the level may be left out.
func parseLanguage(s string) (profile.Language, error) {
	m := languageRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return profile.Language{}, fmt.Errorf("%q: want a language and its level, like English (C2)", s)
	}
	return profile.Language{Name: m[1], Level: strings.TrimSpace(m[2])}, nil
}

// linkLabel names a link after its site: github, scholar, orcid, or the
// host for any other.
func linkLabel(s string) (string, error) {
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" {
		return "", fmt.Errorf("%q: want a full link starting with https://", s)
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	switch {
	case host == "github.com":
		return "github", nil
	case host == "orcid.org":
		return "orcid", nil
	case strings.HasPrefix(host, "scholar.google."):
		return "scholar", nil
	}
	return host, nil
}
