package salary

import (
	"slices"
	"strings"
)

// DutyStations is an official list of the duty stations of each country or
// area.
type DutyStations struct {
	Source    string              `yaml:"source"`
	Circular  string              `yaml:"circular"`
	Effective string              `yaml:"effective"`
	Countries map[string][]string `yaml:"countries"`
	// byCity maps the words of a duty station to its country; "" when the
	// list has the name in two countries.
	byCity map[string]string
}

func loadDutyStations(dir string, pa *PostAdjustment) error {
	if pa == nil || pa.DutyStationsFile == "" {
		return nil
	}
	d := &pa.dutyStations
	if err := decodeBeside(dir, "duty_stations_file", pa.DutyStationsFile, d); err != nil {
		return err
	}
	if !isURL(d.Source) || !isDate(d.Effective) || len(d.Countries) == 0 {
		return bad("%s needs a source URL, an effective date and countries", pa.DutyStationsFile)
	}
	d.index()
	return nil
}

func (d *DutyStations) index() {
	d.byCity = map[string]string{}
	for country, cities := range d.Countries {
		for _, city := range cities {
			for _, name := range spellings(city) {
				key := placeWords(name)
				if other, ok := d.byCity[key]; ok && other != country {
					d.byCity[key] = ""
					continue
				}
				d.byCity[key] = country
			}
		}
	}
}

// spellings are the names a listed duty station goes by: as listed, without
// what the list adds in brackets, and each side of a "/".
func spellings(city string) []string {
	short, _, _ := strings.Cut(city, "(")
	out := append([]string{city, short}, strings.Split(city, "/")...)
	return slices.DeleteFunc(out, func(s string) bool { return placeWords(s) == "" })
}
