package scales

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	wbTitle = regexp.MustCompile(`FY(\d{2}) World Bank Group Salary Scale`)
	// A row is: country, grade, minimum, midpoint, maximum, currency.
	wbRow = regexp.MustCompile(`^\s*(\S.*?)\s{2,}(G[A-Z0-9])\s+([\d,]+)\s+([\d,]+)\s+([\d,]+)\s+([A-Z]{3})\s*$`)
)

func (f *Fetcher) worldBank(ctx context.Context, r Recipe) (output, error) {
	text, err := f.text(ctx, r.Fetch.URL)
	if err != nil {
		return output{}, err
	}
	s := base(r)
	s.Source = r.Fetch.URL
	fy, start, err := fiscalYear(text, f.Today)
	if err != nil {
		return output{}, err
	}
	s.Effective, s.Name = start, s.Name+" (FY"+fy+")"
	for _, line := range strings.Split(text, "\n") {
		m := wbRow.FindStringSubmatch(line)
		if m == nil || m[1] != r.Fetch.Country {
			continue
		}
		if m[6] != r.Currency {
			return output{}, unexpected("grade %s is in %s, not %s", m[2], m[6], r.Currency)
		}
		if err := addRange(s.Grades, r.Fetch, m[2], m[3:6]); err != nil {
			return output{}, err
		}
	}
	return output{scale: s}, checkRanges(s.Grades, r.Fetch)
}

// fiscalYear is the fiscal year the document names, and its first day: FY27
// starts on 1 July 2026.
func fiscalYear(text string, today time.Time) (string, string, error) {
	titles := wbTitle.FindAllStringSubmatch(text, -1)
	if len(titles) == 0 {
		return "", "", unexpected("no title \"FY.. World Bank Group Salary Scale\"")
	}
	fy := titles[0][1]
	for _, t := range titles {
		if t[1] != fy {
			return "", "", unexpected("two fiscal years: FY%s and FY%s", fy, t[1])
		}
	}
	n, err := strconv.Atoi(fy)
	start := time.Date(2000+n-1, time.July, 1, 0, 0, 0, 0, time.UTC)
	if err != nil || start.After(today.AddDate(1, 0, 0)) {
		return "", "", unexpected("fiscal year FY%s is not plausible", fy)
	}
	return fy, start.Format(time.DateOnly), nil
}
