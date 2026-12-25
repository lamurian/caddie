package fit

import "testing"

func TestEvidence(t *testing.T) {
	c := corpus(t, "My notice period is one month", "1 month")
	const history, answer, none = OriginHistory, OriginAnswer, ""
	cases := []struct{ evidence, origin string }{
		{"Built a survival analysis pipeline in R", history},
		{"BUILT a  survival\nanalysis **pipeline** in `R`.", history},
		{"- cut reporting time from two weeks to two days", history}, // wrapped bullet
		{"Cleaned and linked registry data for 40,000 patients", history},
		{"I build reproducible pipelines in R and Python", history}, // about.md, wrapped
		{"Mar 2023 - Present", history},                             // a date line as written
		{"Example-Halvorsen M, Doe J", history},
		{"Data Analyst", history},            // title
		{"Northwind Clinical Data", history}, // organisation
		{"Dutch", history},                   // language name
		{"Dutch (B1)", history},
		{"EU", history}, // work authorisation
		{"Joint models for sparse longitudinal biomarkers", history},
		{"notice period is one month", answer},
		{"survival analysis", none}, // two words, not a field
		{"Analyst", none},
		{"B1", none},
		{"1 month", none},                              // short answers are not history fields
		{"survival analysis pipeline in Python", none}, // not contiguous
		{"two junior analysts Data Analyst", none},     // across two entries
		{"Led a team of twenty statisticians", none},
		{"  ", none},
		{"— … —", none},
	}
	for _, tc := range cases {
		origin, reason := c.find(tc.evidence)
		if origin != tc.origin || (origin == "") == (reason == "") {
			t.Errorf("%q: origin %q reason %q, want %q", tc.evidence, origin, reason, tc.origin)
		}
	}
}

func TestCorpusNeedsValidHistory(t *testing.T) {
	if _, err := NewCorpus(t.TempDir(), nil); err == nil {
		t.Error("want an error without about.md")
	}
}
