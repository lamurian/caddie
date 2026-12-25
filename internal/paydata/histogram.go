package paydata

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/lamurian/caddie/internal/source"
)

// Histogram returns Adzuna's salary distribution. It only has bucket lower
// bounds and counts, so there is no mean or median: MedianBucket is the span
// holding the median.
func (a Adzuna) Histogram(ctx context.Context, q Query) (Figure, error) {
	f, params, err := a.base(q)
	if err != nil {
		return Figure{}, err
	}
	f.Source, f.URL = "Adzuna salary histogram", "https://developer.adzuna.com/docs/histogram"
	f.Location = strings.Join(q.Location, ", ")
	f.Estimated = true
	f.Notes = append(f.Notes,
		"treated as an estimate: Adzuna does not say whether the counts include salaries it predicted",
		"Adzuna does not say whether a salary is gross or net")
	for i, name := range q.Location {
		params.Set(fmt.Sprintf("location%d", i), name)
	}
	var resp struct {
		Histogram map[string]json.Number `json:"histogram"` // counts may be quoted
	}
	if err := a.get(ctx, q.Country, "histogram", params, &resp); err != nil {
		return Figure{}, err
	}
	buckets, err := parseBuckets(resp.Histogram)
	if err != nil {
		return Figure{}, err
	}
	f.Buckets = buckets
	f.describeBuckets()
	return f, nil
}

// parseBuckets sorts the histogram and closes each bucket at the next one.
func parseBuckets(h map[string]json.Number) ([]Bucket, error) {
	var out []Bucket
	total := 0
	for key, count := range h {
		lower, err1 := strconv.ParseFloat(key, 64)
		n, err2 := strconv.Atoi(count.String())
		if err1 != nil || err2 != nil || n < 0 {
			return nil, fmt.Errorf("%w: adzuna: unexpected histogram entry %q: %q",
				source.ErrFetch, key, count)
		}
		total += n
		out = append(out, Bucket{Lower: lower, Count: n})
	}
	if total == 0 {
		return nil, fmt.Errorf("%w: adzuna: the histogram is empty", ErrNoData)
	}
	slices.SortFunc(out, func(a, b Bucket) int { return cmp.Compare(a.Lower, b.Lower) })
	for i := range len(out) - 1 {
		upper := out[i+1].Lower
		out[i].Upper = &upper
	}
	return out, nil
}

// describeBuckets adds sample size and median bucket, unless the counts never
// rise: Adzuna's two descriptions disagree (per bucket, or "this much or
// more"), and only rising counts rule the second out.
func (f *Figure) describeBuckets() {
	rises := len(f.Buckets) == 1
	for i := 1; i < len(f.Buckets); i++ {
		rises = rises || f.Buckets[i].Count > f.Buckets[i-1].Count
	}
	if !rises {
		f.Notes = append(f.Notes, "counts never rise, so they may be cumulative: "+
			"no sample size or median bucket is derived")
		return
	}
	n := 0
	for _, b := range f.Buckets {
		n += b.Count
	}
	f.SampleSize = &n
	if n < MinSample {
		f.Notes = append(f.Notes, "fewer than 10 salaries: buckets only, no statistics")
		return
	}
	low, high := bucketAt(f.Buckets, (n-1)/2), bucketAt(f.Buckets, n/2)
	span := Bucket{Lower: low.Lower, Upper: high.Upper, Count: low.Count}
	if high.Lower != low.Lower {
		span.Count += high.Count
	}
	f.MedianBucket = &span
}

// bucketAt is the bucket holding the salary at position i, counted from 0.
func bucketAt(buckets []Bucket, i int) Bucket {
	seen := 0
	for _, b := range buckets {
		seen += b.Count
		if i < seen {
			return b
		}
	}
	return buckets[len(buckets)-1]
}
