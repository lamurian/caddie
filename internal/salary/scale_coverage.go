package salary

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// ErrNotCovered means the post is at a duty station the scale is not for.
var ErrNotCovered = errors.New("pay scale does not cover this duty station")

// Coverage limits a scale to some duty stations. A scale without it applies
// everywhere.
type Coverage struct {
	// Covers names the duty stations in messages, such as "Washington DC".
	Covers string `yaml:"covers"`
	// Places are the cities, countries and aliases that are covered.
	Places []string `yaml:"places"`
	// Broader are places too wide to decide, such as the station's country.
	Broader []string `yaml:"broader,omitempty"`
}

type notCovered struct{ covers string }

func (e notCovered) Error() string { return "the published scale covers " + e.covers + " only" }
func (e notCovered) Unwrap() error { return ErrNotCovered }

// nowhere are words of a location that names no place.
var nowhere = []string{"remote", "multiple", "various", "home based", "tbd", "to be determined"}

type where int

const (
	outside where = iota
	inside
	unsettled
)

// check says whether a free-text location is covered. It returns ErrNotCovered
// when every place it names is elsewhere, and otherwise, unless every place is
// covered, the condition the figures hold under.
func (c *Coverage) check(location string) (string, error) {
	if c == nil {
		return "", nil
	}
	if strings.TrimSpace(location) == "" {
		return c.condition("the posting states no location"), nil
	}
	var seen []where
	for _, place := range splitPlaces(location) {
		seen = append(seen, c.where(place))
	}
	only := func(w where) bool {
		return !slices.ContainsFunc(seen, func(x where) bool { return x != w })
	}
	switch {
	case only(inside):
		return "", nil
	case only(outside):
		return "", notCovered{c.Covers}
	}
	return c.condition(fmt.Sprintf("the location %q does not settle it", location)), nil
}

func (c *Coverage) condition(why string) string {
	return fmt.Sprintf("holds only if the post is in %s; %s", c.Covers, why)
}

func splitPlaces(location string) []string {
	for _, sep := range []string{"|", " or "} {
		location = strings.ReplaceAll(location, sep, ";")
	}
	var out []string
	for _, p := range strings.Split(location, ";") {
		if strings.TrimSpace(p) != "" {
			out = append(out, p)
		}
	}
	return out
}

func (c *Coverage) where(place string) where {
	words := " " + placeWords(place) + " "
	if slices.ContainsFunc(nowhere, func(n string) bool { return strings.Contains(words, " "+n+" ") }) {
		return unsettled
	}
	if slices.ContainsFunc(c.Places, func(p string) bool {
		return strings.Contains(words, " "+placeWords(p)+" ")
	}) {
		return inside
	}
	parts := locationParts(place)
	broader := nameSet(c.Broader)
	if broader[placeWords(place)] || !slices.ContainsFunc(parts, func(p string) bool {
		w := placeWords(p)
		return w != "" && !broader[w]
	}) {
		return unsettled
	}
	return outside
}

func nameSet(names []string) map[string]bool {
	set := make(map[string]bool, len(names))
	for _, n := range names {
		set[placeWords(n)] = true
	}
	return set
}

func (s *Scale) validateStations() error {
	c := s.Stations
	if c == nil {
		return nil
	}
	if c.Covers == "" || len(c.Places) == 0 {
		return bad("stations needs covers and places")
	}
	if slices.ContainsFunc(append(slices.Clone(c.Places), c.Broader...), func(p string) bool {
		return placeWords(p) == ""
	}) {
		return bad("stations has an empty place")
	}
	return nil
}
