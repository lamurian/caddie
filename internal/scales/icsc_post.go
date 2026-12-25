package scales

import (
	"context"
	"encoding/xml"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/lamurian/caddie/internal/salary"
)

var (
	footnote = regexp.MustCompile(`\s+\d+/?$`)
	circular = regexp.MustCompile(`^CIRC/PAC/(\d+), `)
)

type multiplier struct {
	AsOf    string `xml:"asofdate"`
	Station string `xml:"originalcount"`
	Value   string `xml:"Multiplier"`
}

// postAdjustment reads the multipliers of the date the index page offers, and
// finds the circular of that month, which the XML does not name.
func (f *Fetcher) postAdjustment(ctx context.Context, t *Table,
	pa *salary.PostAdjustment) (map[string]float64, error) {
	links, err := f.links(ctx, t.Index)
	if err != nil {
		return nil, err
	}
	data := ""
	for _, l := range links {
		if strings.Contains(l.url, "pac_DSID_xml.xml") {
			data = l.url
			break
		}
	}
	if data == "" {
		return nil, unexpected("%s links no post adjustment XML", t.Index)
	}
	stations, date, err := f.multipliers(ctx, data)
	if err != nil {
		return nil, err
	}
	if err := t.Count.check(len(stations), "duty stations in the post adjustment"); err != nil {
		return nil, err
	}
	pa.Data, pa.Effective = data, date.Format(time.DateOnly)
	for _, l := range links {
		m := circular.FindStringSubmatch(l.text)
		if month, ok := monthOf(l.text); m != nil && ok && month.Equal(date) {
			pa.Circular, pa.Source = "ICSC/CIRC/PAC/"+m[1], l.url
			return stations, nil
		}
	}
	return nil, unexpected("%s lists no circular for %s", t.Index, date.Format("January 2006"))
}

func (f *Fetcher) multipliers(ctx context.Context, url string) (map[string]float64, time.Time, error) {
	var date time.Time
	raw, err := f.get(ctx, url)
	if err != nil {
		return nil, date, err
	}
	var doc struct {
		Rows []multiplier `xml:"dataroot>dataXML"`
	}
	if err := xml.Unmarshal(raw, &doc); err != nil || len(doc.Rows) == 0 {
		return nil, date, unexpected("%s holds no multipliers (%v)", url, err)
	}
	date, err = time.Parse("2/Jan/2006", doc.Rows[0].AsOf)
	if err != nil || date.Day() != 1 {
		return nil, date, unexpected("%s: date %q", url, doc.Rows[0].AsOf)
	}
	stations := map[string]float64{}
	for _, row := range doc.Rows {
		name, m, err := row.read(doc.Rows[0].AsOf)
		if err != nil {
			return nil, date, err
		}
		if _, twice := stations[name]; twice {
			return nil, date, unexpected("duty station %q appears twice", name)
		}
		stations[name] = m
	}
	return stations, date, nil
}

// read is a row's duty station, without its footnote mark, and multiplier.
func (row multiplier) read(asOf string) (string, float64, error) {
	name := strings.Join(strings.Fields(row.Station), " ")
	name = footnote.ReplaceAllString(name, "")
	m, err := strconv.ParseFloat(row.Value, 64)
	if name == "" || err != nil || math.IsNaN(m) || m < 0 || m > 300 || row.AsOf != asOf {
		return "", 0, unexpected("post adjustment row %q: %q as of %q", row.Station, row.Value, row.AsOf)
	}
	return name, m, nil
}
