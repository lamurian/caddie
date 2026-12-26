package salary

import (
	"slices"
	"strings"
)

// located is a station of the post adjustment table that a location names.
type located struct {
	station string
	// city and country are set when the list of duty stations placed a city.
	city, country string
}

// station finds the one station a free-text duty station names. It returns
// false when nothing matches or when the parts name different stations, so
// that a multiplier is never guessed.
func (pa *PostAdjustment) station(place string) (string, bool) {
	found, unknown := pa.stations(place)
	if len(found) != 1 || unknown {
		return "", false
	}
	return found[0].station, true
}

// stations resolves each location a duty station text lists; unknown says
// that one of them names no station.
func (pa *PostAdjustment) stations(place string) (found []located, unknown bool) {
	idx, err := pa.index()
	if err != nil {
		return nil, true
	}
	if name, ok := idx[placeWords(place)]; ok {
		return []located{{station: name}}, false
	}
	areas := pa.areas(idx)
	var locations []string
	for _, chunk := range splitPlaces(place) {
		if items := countryCityItems(chunk, areas); items != nil {
			locations = append(locations, items...)
			continue
		}
		locations = append(locations, chunk)
	}
	for _, location := range locations {
		at, ok := pa.locate(idx, strings.TrimSpace(location))
		if !ok {
			unknown = true
		} else if !slices.ContainsFunc(found, func(o located) bool { return o.station == at.station }) {
			found = append(found, at)
		}
	}
	return found, unknown
}

// locate finds the station of one location: its name, the "Country-City" form,
// "City, Country", its parts, or a city of the list of duty stations.
func (pa *PostAdjustment) locate(idx map[string]string, place string) (located, bool) {
	if name, ok := idx[placeWords(place)]; ok {
		return located{station: name}, true
	}
	if country, city, ok := splitCountryCity(place, pa.areas(idx)); ok {
		name, ok := pa.inCountry(idx, country, city)
		return located{station: name}, ok
	}
	parts := strings.FieldsFunc(place, func(r rune) bool { return strings.ContainsRune(",;/()", r) })
	// "Paris, France" is listed as "France, Paris".
	reversed := slices.Clone(parts)
	slices.Reverse(reversed)
	if name, ok := idx[placeWords(strings.Join(reversed, " "))]; ok {
		return located{station: name}, true
	}
	if name, ok := matchParts(idx, parts); ok {
		return located{station: name}, true
	}
	country := pa.dutyStations.byCity[placeWords(place)]
	name, ok := entryOf(idx, pa.Stations, country)
	return located{station: name, city: place, country: country}, ok
}

// inCountry is the station of a city where the table lists it in that
// country, else the country's one entry, which covers every duty station. A
// city with a comma must be listed: what follows may be another place.
func (pa *PostAdjustment) inCountry(idx map[string]string, country, city string) (string, bool) {
	name, ok := idx[placeWords(city)]
	if ok && (areaOf(name) == placeWords(city) || sameCountry(areaOf(name), country)) {
		return name, true
	}
	if strings.Contains(city, ",") {
		return "", false
	}
	return entryOf(idx, pa.Stations, country)
}

// areaOf is the country or area a station's name starts with.
func areaOf(station string) string {
	area, _, _ := strings.Cut(station, ",")
	return placeWords(area)
}

func sameCountry(a, b string) bool {
	code := countryNames()[placeWords(a)]
	return placeWords(a) == placeWords(b) || (code != "" && code == countryNames()[placeWords(b)])
}

// entryOf is the one post adjustment entry of a country or area.
func entryOf(idx map[string]string, stations map[string]float64, area string) (string, bool) {
	words := placeWords(area)
	if words == "" {
		return "", false
	}
	if name, ok := idx[words]; ok {
		return name, true
	}
	return only(stations, func(name string) bool { return areaOf(name) == words })
}

// only is the one station that fits.
func only(stations map[string]float64, fits func(string) bool) (string, bool) {
	found := ""
	for name := range stations {
		if !fits(name) {
			continue
		}
		if found != "" {
			return "", false
		}
		found = name
	}
	return found, found != ""
}

// areas says which names are a country's or an area's.
func (pa *PostAdjustment) areas(idx map[string]string) func(string) bool {
	return func(name string) bool {
		words := placeWords(name)
		if isCountryName(name) {
			return true
		}
		for station := range pa.Stations {
			if areaOf(station) == words {
				return true
			}
		}
		return false
	}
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
