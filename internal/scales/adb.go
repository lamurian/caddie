package scales

import (
	"context"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	adbEffective = regexp.MustCompile(`Effective (\d{1,2} [A-Z][a-z]+ \d{4})`)
	// A row is: grade, minimum, midpoint, maximum.
	adbRow = regexp.MustCompile(`^\s*([A-Z]{1,3}\d{1,2})\s+([\d,]+)\s+([\d,]+)\s+([\d,]+)\s*$`)
)

func (f *Fetcher) adb(ctx context.Context, r Recipe) (output, error) {
	document, year, err := f.adbDocument(ctx, r.Fetch)
	if err != nil {
		return output{}, err
	}
	text, err := f.text(ctx, document)
	if err != nil {
		return output{}, err
	}
	for _, words := range []string{r.Fetch.Title, r.Fetch.Unit, r.Fetch.States} {
		if !strings.Contains(text, words) {
			return output{}, unexpected("%s does not say %q", document, words)
		}
	}
	s := base(r)
	s.Source = document
	if s.Effective, err = effectiveIn(text, year); err != nil {
		return output{}, err
	}
	for _, line := range strings.Split(text, "\n") {
		if m := adbRow.FindStringSubmatch(line); m != nil {
			if err := addRange(s.Grades, r.Fetch, m[1], m[2:5]); err != nil {
				return output{}, err
			}
		}
	}
	return output{scale: s}, checkRanges(s.Grades, r.Fetch)
}

// adbDocument is the newest structure of this kind that the careers page
// links, by the year in its file name.
func (f *Fetcher) adbDocument(ctx context.Context, fetch *Fetch) (string, int, error) {
	links, err := f.links(ctx, fetch.Index)
	if err != nil {
		return "", 0, err
	}
	name := regexp.MustCompile("^" + regexp.QuoteMeta(fetch.File) + `-(\d{4})\.pdf$`)
	found, at, ok := newest(links, f.Today, func(l link) (time.Time, bool) {
		m := name.FindStringSubmatch(path.Base(l.url))
		if m == nil {
			return time.Time{}, false
		}
		year, err := strconv.Atoi(m[1])
		return time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC), err == nil
	})
	if !ok {
		return "", 0, unexpected("%s links no %s-<year>.pdf", fetch.Index, fetch.File)
	}
	return found.url, at.Year(), nil
}

// effectiveIn is the date the document states, in the year of its file name.
func effectiveIn(text string, year int) (string, error) {
	m := adbEffective.FindStringSubmatch(text)
	if m == nil {
		return "", unexpected("no \"Effective <date>\"")
	}
	d, err := time.Parse("2 January 2006", m[1])
	if err != nil || d.Year() != year {
		return "", unexpected("effective date %q does not fit the %d document", m[1], year)
	}
	return d.Format(time.DateOnly), nil
}
