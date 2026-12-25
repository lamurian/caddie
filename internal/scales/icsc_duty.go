package scales

import (
	"context"
	"encoding/xml"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/lamurian/caddie/internal/salary"
)

var (
	dutyCircular = regexp.MustCompile(`ICSC/CIRC/HC/[\w./]*\w`)
	dutyDate     = regexp.MustCompile(`Date:\s*([A-Z][a-z]+ \d{4})`)
)

type dutyList struct {
	// Intro is the text of the circular's cover.
	Intro    string `xml:"Textbox2,attr"`
	Stations []struct {
		Country string `xml:"COUNTRY_NAME_3,attr"`
		Name    string `xml:"ds_name2,attr"`
	} `xml:"table4>Detail_Collection>Detail"`
	// Linked stations take the classification of another of their country.
	Linked []struct {
		Country string `xml:"COUNTRY_NAME,attr"`
		Name    string `xml:"DS_NAME_1,attr"`
	} `xml:"table3>Detail_Collection>Detail"`
}

func (f *Fetcher) dutyStations(ctx context.Context, t *Table) (salary.DutyStations, error) {
	out := salary.DutyStations{Source: t.URL, Countries: map[string][]string{}}
	data, err := f.get(ctx, t.URL)
	if err != nil {
		return out, err
	}
	var doc dutyList
	if err := xml.Unmarshal(data, &doc); err != nil {
		return out, unexpected("%s: %v", t.URL, err)
	}
	out.Circular = dutyCircular.FindString(doc.Intro)
	date := dutyDate.FindStringSubmatch(doc.Intro)
	if out.Circular == "" || date == nil {
		return out, unexpected("%s names no circular and date", t.URL)
	}
	month, ok := monthOf(date[1])
	if !ok || month.After(f.Today.AddDate(0, 1, 0)) {
		return out, unexpected("%s: date %q", t.URL, date[1])
	}
	out.Effective = month.Format(time.DateOnly)
	if err := addStations(out.Countries, doc); err != nil {
		return out, err
	}
	return out, t.Count.check(len(out.Countries), "countries in the list of duty stations")
}

func addStations(countries map[string][]string, doc dutyList) error {
	add := func(country, name string) error {
		country, name = strings.ToUpper(strings.TrimSpace(country)), strings.TrimSpace(name)
		if country == "" || name == "" {
			return unexpected("a duty station without a name or country")
		}
		if !slices.Contains(countries[country], name) {
			countries[country] = append(countries[country], name)
		}
		return nil
	}
	for _, s := range doc.Stations {
		if err := add(s.Country, s.Name); err != nil {
			return err
		}
	}
	for _, s := range doc.Linked {
		if countries[strings.ToUpper(strings.TrimSpace(s.Country))] == nil {
			return unexpected("linked duty station %q of an unlisted country %q", s.Name, s.Country)
		}
		if err := add(s.Country, s.Name); err != nil {
			return err
		}
	}
	return nil
}
