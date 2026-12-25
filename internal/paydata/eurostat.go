package paydata

import (
	"context"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lamurian/caddie/internal/source"
)

const eurostatBase = "https://ec.europa.eu/eurostat/api/dissemination/statistics/1.0/data/"

var (
	iscoCode  = regexp.MustCompile(`^(?:OC)?([0-9])[0-9]{0,3}$`)
	isoAlpha2 = regexp.MustCompile(`^[A-Z]{2}$`)
	// eurostatGeo maps the ISO codes Eurostat spells its own way.
	eurostatGeo = map[string]string{"GR": "EL", "GB": "UK"}
)

// Eurostat reads the Structure of Earnings Survey; no key is needed.
type Eurostat struct {
	Client source.Doer
	Now    func() time.Time // nil means time.Now
}

// survey is one dataset query. Indicators name the cells that become a
// Figure's mean, median and deciles.
type survey struct {
	dataset, since       string
	filters              [][2]string
	mean, median, lo, hi string
}

// surveys are the newest mean (2022) and the newest medians by occupation.
// Both cover full-time and part-time staff as full-time equivalents.
var surveys = []survey{
	{
		dataset: "earn_ses22_49", mean: "ERN",
		filters: [][2]string{{"unit", "EUR"}, {"sizeclas", "GE10"}, {"indic_se", "ERN"}},
	},
	{
		dataset: "earn_ses_annual", since: "2018",
		filters: [][2]string{{"age", "TOTAL"}, {"worktime", "TOT_FTE"}, {"indic_se", "MEAN_E_EUR"},
			{"indic_se", "MED_E_EUR"}, {"indic_se", "D1_E_EUR"}, {"indic_se", "D9_E_EUR"}},
		mean: "MEAN_E_EUR", median: "MED_E_EUR", lo: "D1_E_EUR", hi: "D9_E_EUR",
	},
}

func (s survey) url(geo, isco string) string {
	q := []string{"lang=en", "geo=" + geo, "isco08=" + isco, "sex=T", "nace_r2=B-S_X_O"}
	for _, f := range s.filters {
		q = append(q, f[0]+"="+f[1])
	}
	if s.since != "" {
		q = append(q, "sinceTimePeriod="+s.since)
	}
	return eurostatBase + s.dataset + "?" + strings.Join(q, "&")
}

// Earnings returns gross annual earnings in euro for the ISCO-08 major group
// of isco ("2", "OC2" or "2120") in country: the 2022 mean, and the newest
// survey that has a median. Each Figure has one reference year.
func (e Eurostat) Earnings(ctx context.Context, country, isco string) ([]Figure, error) {
	country = strings.ToUpper(country)
	group := iscoCode.FindStringSubmatch(strings.ToUpper(isco))
	if group == nil {
		return nil, fmt.Errorf("%w: %q is not an ISCO-08 code (1 to 4 digits)", ErrInput, isco)
	}
	if !isoAlpha2.MatchString(country) {
		return nil, fmt.Errorf("%w: %q is not a two-letter country code", ErrInput, country)
	}
	geo := country
	if g, ok := eurostatGeo[country]; ok {
		geo = g
	}
	var out []Figure
	for _, s := range surveys {
		u := s.url(geo, "OC"+group[1])
		var data jsonStat
		if err := getJSON(ctx, e.Client, u, &data); err != nil {
			return nil, err
		}
		f := Figure{
			Source: "Eurostat Structure of Earnings Survey (" + s.dataset + ")", URL: u,
			Retrieved: today(e.Now), Country: country, Currency: "EUR", Period: "year", Basis: Gross,
			Notes: []string{"ISCO-08 major group " + group[1] + ", full-time equivalents",
				"enterprises with 10 or more employees; public administration and international " +
					"organisations are not covered"},
		}
		if f.fill(data, s) {
			out = append(out, f)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%w: eurostat has no earnings for %s, ISCO group %s", ErrNoData, country, group[1])
	}
	return out, nil
}

// fill takes the newest year of data that has the survey's headline cell
// (the median if it asks for one, else the mean). It reports whether any did.
func (f *Figure) fill(data jsonStat, s survey) bool {
	headline := s.mean
	if s.median != "" {
		headline = s.median
	}
	years := slices.Sorted(maps.Keys(data.Dimension["time"].Category.Index))
	for _, year := range slices.Backward(years) {
		get := func(indicator string) *float64 {
			if indicator == "" {
				return nil
			}
			v, flag := data.cell(map[string]string{"time": year, "indic_se": indicator})
			if v != nil {
				f.flag(flag)
			}
			return v
		}
		if get(headline) == nil {
			continue
		}
		f.Year, _ = strconv.Atoi(year)
		f.Mean, f.Median = get(s.mean), get(s.median)
		if lo, hi := get(s.lo), get(s.hi); lo != nil && hi != nil {
			f.Range = &Range{Low: *lo, High: *hi, Of: "first to ninth decile"}
		}
		return true
	}
	return false
}

// flag records a Eurostat status flag once; "e" marks an estimate.
func (f *Figure) flag(flag string) {
	note := "Eurostat flag: " + flag
	if flag == "" || slices.Contains(f.Notes, note) {
		return
	}
	f.Estimated = f.Estimated || strings.Contains(flag, "e")
	f.Notes = append(f.Notes, note)
}
