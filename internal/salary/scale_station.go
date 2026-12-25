package salary

import (
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// placeWords lowers a place name, drops accents and punctuation, and returns
// its words joined by single spaces.
func placeWords(name string) string {
	plain := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	out, _, err := transform.String(plain, name)
	if err != nil {
		out = name
	}
	words := strings.FieldsFunc(strings.ToLower(out), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	return strings.Join(words, " ")
}

// index maps the words of every station name and alias to the station name.
func (pa *PostAdjustment) index() (map[string]string, error) {
	idx := make(map[string]string, len(pa.Stations)+len(pa.Aliases))
	for name, multiplier := range pa.Stations {
		key := placeWords(name)
		if _, dup := idx[key]; dup || key == "" || multiplier < 0 {
			return nil, bad("station %q is repeated, empty or negative", name)
		}
		idx[key] = name
	}
	for alias, name := range pa.Aliases {
		if _, ok := pa.Stations[name]; !ok {
			return nil, bad("alias %q points at unknown station %q", alias, name)
		}
		key := placeWords(alias)
		if other, ok := idx[key]; ok && other != name {
			return nil, bad("alias %q already means %q", alias, other)
		}
		idx[key] = name
	}
	return idx, nil
}

// station finds the one station a free-text duty station names. It returns
// false when nothing matches or when the parts name different stations, so
// that a multiplier is never guessed.
func (pa *PostAdjustment) station(place string) (string, bool) {
	idx, err := pa.index()
	if err != nil {
		return "", false
	}
	if name, ok := idx[placeWords(place)]; ok {
		return name, true
	}
	parts := strings.FieldsFunc(place, func(r rune) bool { return strings.ContainsRune(",;/()", r) })
	// "Paris, France" is listed as "France, Paris".
	reversed := slices.Clone(parts)
	slices.Reverse(reversed)
	if name, ok := idx[placeWords(strings.Join(reversed, " "))]; ok {
		return name, true
	}
	return matchParts(idx, parts)
}

// matchParts takes the longest run of parts at each position, so that
// "Goma, Congo, Dem. Rep." is not read as "Congo".
func matchParts(idx map[string]string, parts []string) (string, bool) {
	found := ""
	for i := 0; i < len(parts); {
		name, next := longestRun(idx, parts, i)
		i = next
		if name == "" {
			continue
		}
		if found != "" && found != name {
			return "", false
		}
		found = name
	}
	return found, found != ""
}

func longestRun(idx map[string]string, parts []string, from int) (string, int) {
	for to := len(parts); to > from; to-- {
		if name, ok := idx[placeWords(strings.Join(parts[from:to], " "))]; ok {
			return name, to
		}
	}
	return "", from + 1
}
