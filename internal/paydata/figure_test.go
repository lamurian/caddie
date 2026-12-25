package paydata

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSummarise(t *testing.T) {
	ten := []float64{10, 9, 8, 7, 6, 5, 4, 3, 2, 1}
	cases := []struct {
		name                 string
		values               []float64
		mean, median         any
		kept, low, rangeHigh any
	}{
		{"nine: values only", ten[:9], "absent", "absent", 9, "absent", "absent"},
		{"ten: even count", ten, 5.5, 5.5, 0, 1.0, 10.0},
		{"eleven: odd count", append([]float64{110}, ten...), 15.0, 6.0, 0, 1.0, 110.0},
	}
	for _, c := range cases {
		var f Figure
		f.summarise(c.values)
		var low, high any = "absent", "absent"
		if f.Range != nil {
			low, high = f.Range.Low, f.Range.High
		}
		got := []any{*f.SampleSize, num(f.Mean), num(f.Median), len(f.Values), low, high}
		want := []any{len(c.values), c.mean, c.median, c.kept, c.low, c.rangeHigh}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("%s: got %v, want %v", c.name, got, want)
				break
			}
		}
	}
}

func TestFigureJSONKeepsAbsentApartFromZero(t *testing.T) {
	zero, size := 0.0, 0
	absent, err := json.Marshal(Figure{})
	if err != nil {
		t.Fatal(err)
	}
	present, err := json.Marshal(Figure{Mean: &zero, Median: &zero, SampleSize: &size})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"mean"`, `"median"`, `"sample_size"`} {
		if strings.Contains(string(absent), key) || !strings.Contains(string(present), key) {
			t.Errorf("%s: absent %s, present %s", key, absent, present)
		}
	}
}
