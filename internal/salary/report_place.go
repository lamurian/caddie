package salary

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
)

// otherNames are spellings of countries besides their English short names,
// several as the UN writes them.
var otherNames = map[string]string{
	"the netherlands": "NL", "usa": "US", "uk": "GB", "united states of america": "US",
	"czech republic": "CZ", "turkiye": "TR", "turkey": "TR", "korea": "KR", "viet nam": "VN",
	"korea republic of": "KR", "republic of korea": "KR", "korea dem peo rep of": "KP",
	"democratic republic of the congo": "CD", "eswatini": "SZ", "north macedonia": "MK",
	"cabo verde": "CV", "georgia republic of": "GE", "myanmar": "MM",
}

// doubtfulNames are also names of US states or parts of them.
var doubtfulNames = []string{"georgia"}

// usStates are two-letter codes that in a location may mean a US state.
var usStates = strings.Fields("AL AK AZ AR CA CO CT DE FL GA HI ID IL IN IA KS KY LA ME MD MA MI MN " +
	"MS MO MT NE NV NH NJ NM NY NC ND OH OK OR PA RI SC SD TN TX UT VT VA WA WV WI WY DC PR")

var countryNames = sync.OnceValue(func() map[string]string {
	names := map[string]string{}
	english := display.English.Regions()
	for a := 'A'; a <= 'Z'; a++ {
		for b := 'A'; b <= 'Z'; b++ {
			code := string([]rune{a, b})
			r, err := language.ParseRegion(code)
			if err != nil || !r.IsCountry() || r.Canonicalize() != r {
				continue
			}
			// "Bosnia & Herzegovina" is also written with "and".
			short := english.Name(r)
			for _, name := range []string{short, strings.ReplaceAll(short, "&", "and")} {
				if words := placeWords(name); words != "" {
					names[words] = code
				}
			}
		}
	}
	for name, code := range otherNames {
		names[name] = code
	}
	for _, name := range doubtfulNames {
		delete(names, name)
	}
	return names
})

// locationParts splits a location at punctuation and spaced dashes.
func locationParts(location string) []string {
	for _, dash := range []string{" - ", " – ", " — "} {
		location = strings.ReplaceAll(location, dash, ",")
	}
	return strings.FieldsFunc(location, func(r rune) bool { return strings.ContainsRune(",;/()|", r) })
}

// countryOf is the one country a location names, by name or by a two-letter
// code at its end; "" when it names none, several or an ambiguous code.
func countryOf(location string) string {
	names := countryNames()
	parts := locationParts(location)
	found := ""
	for i, part := range parts {
		code, ok := names[placeWords(part)]
		if country, _, split := splitCountryCity(strings.TrimSpace(part), isCountryName); !ok && split {
			code, ok = names[placeWords(country)], true
		}
		if !ok && i == len(parts)-1 && i > 0 {
			code, ok = codeOf(strings.TrimSpace(part))
		}
		if !ok {
			continue
		}
		if found != "" && found != code {
			return ""
		}
		found = code
	}
	return found
}

// codeOf accepts an upper-case country code that is not also a US state.
func codeOf(part string) (string, bool) {
	if !countryCode.MatchString(part) || slices.Contains(usStates, part) {
		return "", false
	}
	if part == "UK" {
		return "GB", true
	}
	r, err := language.ParseRegion(part)
	return part, err == nil && r.IsCountry()
}

// cityOf is the city a location starts with, or "" when it starts with a
// country or names no single place.
func cityOf(location string) string {
	switch items := countryCityItems(strings.TrimSpace(location), isCountryName); {
	case len(items) > 1:
		return ""
	case len(items) == 1:
		_, city, _ := splitCountryCity(items[0], isCountryName)
		return city
	}
	parts := locationParts(location)
	if len(parts) == 0 || strings.ContainsAny(location, ";|") {
		return ""
	}
	city := strings.TrimSpace(parts[0])
	words := " " + placeWords(city) + " "
	_, isCountry := countryNames()[placeWords(city)]
	if isCountry || countryCode.MatchString(city) ||
		slices.ContainsFunc(nowhere, func(n string) bool { return strings.Contains(words, " "+n+" ") }) {
		return ""
	}
	return city
}

func noCountry(location string) string {
	return fmt.Sprintf("no single country can be read from the location %q; pass --country", location)
}
