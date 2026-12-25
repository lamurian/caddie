package salary

import (
	"regexp"
	"slices"
	"strings"
)

// postKind is what a posting says a post is, in the words scales use in
// applies_to and excludes.
type postKind struct {
	name string
	// general is the wider kind a scale may exclude instead.
	general string
	// fromTitle is set when only the title says so.
	fromTitle bool
}

// kindRule reads a kind from a phrase of the contract, and of the title too
// when title is set.
type kindRule struct {
	phrase, name, general string
	title                 bool
}

// kindRules are tried in order; a matched phrase is used up, so that
// "extended term consultant" is not read as "consultant" as well.
var kindRules = []kindRule{
	{"extended term consultant", "extended-term-consultant", "consultancy", true},
	{"extended term temporary", "extended-term-temporary", "", true},
	{"short term consultant", "short-term-consultant", "consultancy", true},
	{"short term temporary", "short-term-temporary", "temporary", true},
	{"et consultant", "extended-term-consultant", "consultancy", true},
	{"st consultant", "short-term-consultant", "consultancy", true},
	{"stc", "short-term-consultant", "consultancy", true},
	{"stt", "short-term-temporary", "temporary", true},
	{"independent contractor", "independent-contractor", "individual-contractor", true},
	{"individual contractor", "individual-contractor", "", true},
	{"individual contractors", "individual-contractor", "", true},
	{"consultancy", "consultancy", "", true},
	{"consultant", "consultancy", "", true},
	{"consultants", "consultancy", "", true},
	{"contractor", "individual-contractor", "", false},
	{"special service agreement", "individual-contractor", "", false},
	{"personnel services agreement", "individual-contractor", "", false},
	{"service contract", "individual-contractor", "", false},
	{"ipsa", "individual-contractor", "", false},
	{"ssa", "individual-contractor", "", false},
	{"ic", "individual-contractor", "", false},
	{"internship", "internship", "", true},
	{"internships", "internship", "", true},
	{"intern", "internship", "", true},
	{"interns", "internship", "", true},
	{"un volunteer", "volunteer", "", true},
	{"volunteer", "volunteer", "", false},
	{"unv", "volunteer", "", false},
	{"temporary", "temporary", "", false},
	{"secondment", "secondment", "", false},
	{"seconded", "secondment", "", false},
	{"general service", "general-service", "", true},
	{"national professional officer", "national-professional-officer", "", true},
	{"national officer", "national-professional-officer", "", true},
	{"local staff", "local-staff", "", true},
	{"national staff", "local-staff", "", true},
	{"locally recruited", "local-staff", "", true},
	{"local recruitment", "local-staff", "", true},
	{"local post", "local-staff", "", true},
	{"local position", "local-staff", "", true},
	{"national position", "local-staff", "", true},
}

var (
	generalGrade  = regexp.MustCompile(`^G[1-7]$`)
	nationalGrade = regexp.MustCompile(`^NO[A-E]$`)
)

// postKinds reads what kind of post a contract, title and grade describe.
func postKinds(contract, title, grade string) []postKind {
	out := matchKinds(contract, false)
	for _, k := range matchKinds(title, true) {
		if !slices.ContainsFunc(out, func(o postKind) bool { return o.name == k.name }) {
			k.fromTitle = true
			out = append(out, k)
		}
	}
	switch key := gradeKey(grade); {
	case generalGrade.MatchString(key):
		out = append(out, postKind{name: "general-service"})
	case nationalGrade.MatchString(key):
		out = append(out, postKind{name: "national-professional-officer"})
	}
	return out
}

func matchKinds(text string, isTitle bool) []postKind {
	words := " " + placeWords(text) + " "
	var out []postKind
	for _, r := range kindRules {
		phrase := " " + r.phrase + " "
		if (isTitle && !r.title) || !strings.Contains(words, phrase) {
			continue
		}
		words = strings.ReplaceAll(words, phrase, " ")
		out = append(out, postKind{name: r.name, general: r.general})
	}
	return out
}

// excludedKind returns the first of the kinds the scale does not apply to. A
// kind the scale lists in applies_to wins over its wider kind.
func (s *Scale) excludedKind(kinds []postKind) (string, bool) {
	for _, k := range kinds {
		if slices.Contains(s.AppliesTo, k.name) {
			continue
		}
		if s.Excluded(k.name) || (k.general != "" && s.Excluded(k.general)) {
			return k.name, true
		}
	}
	return "", false
}
