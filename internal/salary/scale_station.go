package salary

import (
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
