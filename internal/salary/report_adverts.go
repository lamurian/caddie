package salary

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/lamurian/caddie/internal/paydata"
	"github.com/lamurian/caddie/internal/source"
)

const adzunaName = "Adzuna job adverts"

var aside = regexp.MustCompile(`\([^)]*\)|\[[^\]]*\]`)

// searchTitle cuts what an advert title would not repeat: asides in brackets
// and whatever follows a separator, such as a reference number.
func searchTitle(title string) string {
	t := aside.ReplaceAllString(title, " ")
	for _, sep := range []string{" / ", " | ", " - ", " – ", " — "} {
		t, _, _ = strings.Cut(t, sep)
	}
	return strings.Join(strings.Fields(t), " ")
}

// adverts asks Adzuna for the salaries current adverts state; when none does,
// for its histogram of the title across the country.
func (b *builder) adverts(ctx context.Context) error {
	job := b.report.Job
	a := paydata.Adzuna{Client: b.in.Client, ID: b.in.AdzunaID, Key: b.in.AdzunaKey, Now: b.now}
	if a.ID != "" && a.Key != "" && job.Country == "" {
		b.miss(KindAdverts, adzunaName, noCountry(job.Location), "")
		return nil
	}
	q := paydata.Query{Country: job.Country, What: searchTitle(job.Title), Where: cityOf(job.Location)}
	name := adzunaName
	f, err := a.Adverts(ctx, q)
	if errors.Is(err, paydata.ErrNoData) {
		b.miss(KindAdverts, name, err.Error(), "")
		name = "Adzuna salary histogram"
		f, err = a.Histogram(ctx, q)
	}
	if err != nil {
		return b.gap(KindAdverts, name, err)
	}
	b.add(payFigure(KindAdverts, f))
	return nil
}

// gap records a source that could not answer; any other failure is returned.
func (b *builder) gap(kind, name string, err error) error {
	for _, expected := range []error{
		paydata.ErrNotConfigured, paydata.ErrInput, paydata.ErrNoData, source.ErrFetch,
	} {
		if errors.Is(err, expected) {
			b.miss(kind, name, err.Error(), "")
			return nil
		}
	}
	return err
}

func payFigure(kind string, f paydata.Figure) Figure {
	out := Figure{
		Kind: kind, Source: f.Source, URL: f.URL, Date: f.Retrieved, Year: f.Year,
		Currency: f.Currency, Period: f.Period, Basis: f.Basis, Estimated: f.Estimated,
		SampleSize: f.SampleSize, Range: f.Range, Mean: f.Mean, Median: f.Median,
		Values: f.Values, Buckets: f.Buckets, MedianBucket: f.MedianBucket, Notes: f.Notes,
	}
	if f.Year != 0 {
		out.Date = "" // a survey is dated by its year, not by when it was read
	}
	return out
}
