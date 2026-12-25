package paydata

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/source"
)

func histogram(t *testing.T, route string, q Query) (Figure, *fakeDoer, error) {
	t.Helper()
	fake := newFake(t, map[string]string{"/histogram?": route})
	f, err := client(fake).Histogram(context.Background(), q)
	return f, fake, err
}

// span prints the median bucket, or "none".
func span(b *Bucket) string {
	if b == nil {
		return "none"
	}
	return fmt.Sprintf("%v-%v:%d", b.Lower, num(b.Upper), b.Count)
}

func TestHistogramMedianBucket(t *testing.T) {
	q := Query{Country: "gb", What: "analyst", Where: "Leeds", Location: []string{"UK", "London"}}
	f, fake, err := histogram(t, "adzuna-histogram.json", q)
	if err != nil {
		t.Fatal(err)
	}
	got := fmt.Sprintln(*f.SampleSize, span(f.MedianBucket), len(f.Buckets), f.Mean, f.Median, f.Estimated)
	if got != "30 40000-50000:7 6 <nil> <nil> true\n" {
		t.Errorf("got %s", got)
	}
	if f.Location != "UK, London" || f.Currency != "GBP" || f.Basis != Unknown {
		t.Errorf("meta %+v", f)
	}
	if !strings.Contains(fake.calls[0], "location0=UK&location1=London") ||
		strings.Contains(fake.calls[0], "Leeds") {
		t.Errorf("url %s", fake.calls[0])
	}
}

func TestHistogramStatistics(t *testing.T) {
	cases := []struct{ name, body, size, median string }{
		{"straddles two buckets", `{"histogram":{"10":5,"20":6,"30":1}}`, "12", "20-30:6"},
		{"even split", `{"histogram":{"10":5,"20":6,"30":0,"40":1}}`, "12", "20-30:6"},
		{"split between buckets", `{"histogram":{"10":4,"20":6,"30":10}}`, "20", "20-absent:16"},
		{"top bucket", `{"histogram":{"10":1,"20":20}}`, "21", "20-absent:20"},
		{"one bucket", `{"histogram":{"10":12}}`, "12", "10-absent:12"},
		{"under ten", "adzuna-histogram-few.json", "8", "none"},
		{"never rising", "adzuna-histogram-falling.json", "absent", "none"},
	}
	for _, c := range cases {
		f, _, err := histogram(t, c.body, analyst)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		size := "absent"
		if f.SampleSize != nil {
			size = fmt.Sprint(*f.SampleSize)
		}
		if size != c.size || span(f.MedianBucket) != c.median {
			t.Errorf("%s: size %s median %s, want %s %s", c.name, size, span(f.MedianBucket), c.size, c.median)
		}
	}
}

func TestHistogramBadAnswers(t *testing.T) {
	cases := []struct {
		body string
		want error
	}{
		{`{"histogram":{}}`, ErrNoData},
		{`{"histogram":{"10":0}}`, ErrNoData},
		{`{"histogram":{"ten":3}}`, source.ErrFetch},
		{`{"histogram":{"10":-1}}`, source.ErrFetch},
	}
	for _, c := range cases {
		if _, _, err := histogram(t, c.body, analyst); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.body, err, c.want)
		}
	}
}
