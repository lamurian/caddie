package config

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const navigatorYAML = `
visa: {sponsorship: required, notes: "Partner needs the right to work"}
family:
  relocating_with: [partner, child]
  needs:
    - {need: international school, importance: required}
    - {need: partner can work, importance: helpful}
  max_travel_percent: 20
career:
  direction: "Lead health-data programmes"
  want_more_of: [programme leadership]
  want_less_of: [routine reporting]
`

func TestNavigatorSectionsParse(t *testing.T) {
	p, err := ParsePreferences("p.yml", []byte(navigatorYAML))
	if err != nil {
		t.Fatal(err)
	}
	want := Family{
		RelocatingWith: []string{"partner", "child"},
		Needs: []Need{
			{Need: "international school", Importance: ImportanceRequired},
			{Need: "partner can work", Importance: ImportanceHelpful},
		},
		MaxTravelPercent: 20,
	}
	if !reflect.DeepEqual(p.Family, want) {
		t.Errorf("family: %+v", p.Family)
	}
	if p.Visa.Sponsorship != "required" || p.Career.Direction != "Lead health-data programmes" ||
		!slices.Equal(p.Career.WantMoreOf, []string{"programme leadership"}) ||
		!slices.Equal(p.Career.WantLessOf, []string{"routine reporting"}) {
		t.Errorf("visa %+v, career %+v", p.Visa, p.Career)
	}
}

func TestFamilyNeverInJSON(t *testing.T) {
	p, err := ParsePreferences("p.yml", []byte(navigatorYAML))
	if err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, private := range []string{`"family"`, "international school", "relocating_with"} {
		if strings.Contains(string(out), private) {
			t.Errorf("family leaked %q: %s", private, out)
		}
	}
}

func TestNavigatorErrors(t *testing.T) {
	cases := map[string]string{
		"visa: {sponsorship: maybe}\n":                "visa.sponsorship",
		"visa: {sponsor: required}\n":                 "field sponsor not found",
		"family: {max_travel_percent: 101}\n":         "family.max_travel_percent",
		"family: {max_travel_percent: -1}\n":          "family.max_travel_percent",
		"family: {needs: [{need: school}]}\n":         "family.needs[0].importance",
		"family: {needs: [{importance: required}]}\n": "family.needs[0].need",
		"family: {needs: [{need: x, weight: 1}]}\n":   "field weight not found",
		"career: {want_more: [leading]}\n":            "field want_more not found",
	}
	for input, want := range cases {
		_, err := ParsePreferences("p.yml", []byte(input))
		if err == nil || !strings.Contains(err.Error(), want) || !errors.Is(err, ErrConfig) {
			t.Errorf("%q: got %v, want error containing %q", input, err, want)
		}
	}
}

func TestRemovedKeysAreIgnored(t *testing.T) {
	cases := map[string][]string{
		"ranking: {top_n: 0, weights: {skills_match: 1}}\n": {"ranking"},
		"ranking:\n":                                {"ranking"},
		"apply: {require_gate: false}\n":            {"apply.require_gate"},
		"apply: {follow_up_days: 3}\n":              nil,
		"roles: {include: [analyst]}\n":             {"roles.include"},
		"roles: {exclude: [intern]}\n":              nil,
		"ranking: 1\napply: {require_gate: true}\n": {"ranking", "apply.require_gate"},
	}
	for input, want := range cases {
		p, err := ParsePreferences("p.yml", []byte(input))
		if err != nil || !slices.Equal(p.RemovedKeys(), want) {
			t.Errorf("%q: got %v, %v, want %v", input, p.RemovedKeys(), err, want)
		}
	}
}
