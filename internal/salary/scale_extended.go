package salary

import (
	"regexp"
	"slices"
)

// The short forms of the World Bank's extended-term posts. "ETC" counts in
// capitals only and not before a full stop: "etc." is not a contract.
var (
	etShort = regexp.MustCompile(`(?i)\bE\.? ?T\.? +(consultant|temporary)\b`)
	etWord  = regexp.MustCompile(`\bETC\b([^.]|$)`)
)

// namesExtendedTerm reports whether the scale says anything of extended-term
// posts; only then are their short forms read.
func (s *Scale) namesExtendedTerm() bool {
	return slices.ContainsFunc([]string{"extended-term-consultant", "extended-term-temporary"},
		func(kind string) bool { return slices.Contains(s.AppliesTo, kind) || s.Excluded(kind) })
}

// kinds reads the kind of post as this scale words it.
func (s *Scale) kinds(q Query) []postKind {
	return kindsOf(s.namesExtendedTerm(), q.Contract, q.Title, q.Grade)
}

// kindsOf is postKinds; with extended set, the short forms are spelled out
// first, and an extended-term consultant is not also a plain consultant.
func kindsOf(extended bool, contract, title, grade string) []postKind {
	if !extended {
		return postKinds(contract, title, grade)
	}
	spell := func(s string) string {
		return etWord.ReplaceAllString(etShort.ReplaceAllString(s, "extended term $1"), "extended term consultant$1")
	}
	out := postKinds(spell(contract), spell(title), grade)
	named := func(name string) func(postKind) bool {
		return func(k postKind) bool { return k.name == name }
	}
	if slices.ContainsFunc(out, named("extended-term-consultant")) {
		out = slices.DeleteFunc(out, named("consultancy"))
	}
	return out
}
