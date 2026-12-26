package salary

import "strings"

// splitCountryCity reads the "Country-City" form of WHO's careers site
// (Oracle Taleo), such as "Congo-Brazzaville". The country is the longest part
// before an unspaced hyphen that isArea knows, so hyphenated names stay whole.
func splitCountryCity(item string, isArea func(string) bool) (country, city string, ok bool) {
	for i := len(item) - 2; i > 0; i-- {
		if item[i] != '-' || item[i-1] == ' ' || item[i+1] == ' ' {
			continue
		}
		if isArea(item[:i]) {
			return item[:i], item[i+1:], true
		}
	}
	return "", "", false
}

// countryCityItems reads a comma-separated list of "Country-City" and country
// names, where a name may hold a comma ("Korea, Republic of-Seoul"). It is nil
// when some part is neither.
func countryCityItems(list string, isArea func(string) bool) []string {
	parts := strings.Split(list, ",")
	var out []string
	for from := 0; from < len(parts); {
		item, next := longestItem(parts, from, isArea)
		if item == "" {
			return nil
		}
		out, from = append(out, item), next
	}
	return out
}

func longestItem(parts []string, from int, isArea func(string) bool) (string, int) {
	for to := len(parts); to > from; to-- {
		item := strings.TrimSpace(strings.Join(parts[from:to], ","))
		// A comma after the hyphen starts the next item.
		if _, city, ok := splitCountryCity(item, isArea); ok && !strings.Contains(city, ",") || isArea(item) {
			return item, to
		}
	}
	return "", from + 1
}

// isCountryName reports whether a name is a country's.
func isCountryName(name string) bool {
	_, ok := countryNames()[placeWords(name)]
	return ok
}
