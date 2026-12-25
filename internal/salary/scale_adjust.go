package salary

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// maxListed is the most duty stations whose ranges a note gives.
const maxListed = 4

// adjust applies net x (1 + multiplier/100), rounded to a whole unit, or says
// why the duty station's post adjustment is not known.
func (r *Result) adjust(pa *PostAdjustment, q Query) {
	if pa == nil {
		return
	}
	r.Sources = append(r.Sources, Ref{
		Kind: "post adjustment", URL: pa.Source, Effective: pa.Effective, Circular: pa.Circular,
	})
	r.warnStale("the post adjustment", pa.Effective, q.Today)
	found, unknown := pa.stations(q.Station)
	at, how, ok := pa.choose(found, unknown, q.Country)
	if !ok {
		note := unknownStation(q.Station)
		if len(found) > 1 {
			note = r.several(pa, found, unknown)
		}
		r.PostAdjustment = &Adjustment{Note: note}
		return
	}
	if at.country != "" {
		how = r.placed(pa, at, q)
	}
	m := pa.Stations[at.station]
	r.PostAdjustment = &Adjustment{Known: true, Station: at.station, Multiplier: &m,
		Note: strings.TrimSpace(pa.Note + " " + how)}
	for _, p := range []*Point{r.First, r.Last, r.Entry, r.Midpoint} {
		if p != nil {
			p.TakeHome = takeHome(p.Amount, m)
		}
	}
}

func takeHome(base, multiplier float64) float64 { return math.Round(base * (1 + multiplier/100)) }

// choose takes the one station the location names, else the one --country
// settles: among those listed, or the country's one entry. how says so.
func (pa *PostAdjustment) choose(found []located, unknown bool, code string) (at located, how string, ok bool) {
	if len(found) == 1 && !unknown {
		return found[0], "", true
	}
	if code == "" {
		return located{}, "", false
	}
	how = "The duty station was placed by --country " + code + "."
	listed := slices.DeleteFunc(slices.Clone(found), func(l located) bool {
		return countryNames()[areaOf(l.station)] != code
	})
	if len(listed) == 1 {
		return listed[0], how, true
	}
	if len(found) > 0 && !unknown {
		return located{}, "", false
	}
	name, ok := pa.countryEntry(code)
	return located{station: name}, how, ok
}

// countryEntry is the one post adjustment entry of a country code.
func (pa *PostAdjustment) countryEntry(code string) (string, bool) {
	idx, err := pa.index()
	if err != nil {
		return "", false
	}
	named := map[string]float64{}
	for words, name := range idx {
		if countryNames()[words] == code {
			named[name] = 0
		}
	}
	if len(named) > 0 {
		return only(named, func(string) bool { return true })
	}
	return only(pa.Stations, func(name string) bool { return countryNames()[areaOf(name)] == code })
}

// placed records the list that put a city in its country.
func (r *Result) placed(pa *PostAdjustment, at located, q Query) string {
	d := pa.dutyStations
	r.Sources = append(r.Sources, Ref{Kind: "duty station country", URL: d.Source,
		Effective: d.Effective, Circular: d.Circular})
	r.warnStale("the list of duty stations", d.Effective, q.Today)
	return fmt.Sprintf("%s is a duty station of %s in %s; the circular gives that country one post adjustment.",
		at.city, at.country, d.Circular)
}

// several gives the range at each listed station, as there is no one total.
func (r *Result) several(pa *PostAdjustment, found []located, unknown bool) string {
	var out []string
	for _, at := range found[:min(maxListed, len(found))] {
		m := pa.Stations[at.station]
		out = append(out, fmt.Sprintf("%s (%.1f%%) %.0f to %.0f", at.station, m,
			takeHome(r.First.Amount, m), takeHome(r.Last.Amount, m)))
	}
	if more := len(found) - len(out); more > 0 {
		out = append(out, fmt.Sprintf("and %d more", more))
	}
	if unknown {
		out = append(out, "and a place whose post adjustment is not known")
	}
	return "the posting lists several duty stations, so there is no single take-home total: " +
		strings.Join(out, "; ")
}

func unknownStation(station string) string {
	if station == "" {
		return "no duty station given; take-home pay is not known"
	}
	return fmt.Sprintf("post adjustment is not known for %q; take-home pay is not known", station)
}
