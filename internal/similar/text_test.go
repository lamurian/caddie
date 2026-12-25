package similar

import (
	"reflect"
	"testing"
)

// P-3, P3 and "P 3" are one grade, and filler words are not matched.
func TestTitleReading(t *testing.T) {
	for _, title := range []string{"Senior Officer of Data and Systems (P-3)",
		"Officer, Data Systems, P3", "Officer for the Data Systems - P 3 / 260862"} {
		grade := gradeOf(title, "")
		got := titleWords(title, grade)
		if grade != "P-3" || !reflect.DeepEqual(got, []string{"officer", "data", "system"}) {
			t.Errorf("%q: grade %q, words %v", title, grade, got)
		}
	}
	if gradeOf("Officer", "p 3") != "P-3" || gradeOf("x", "TI2") != "TI2" {
		t.Error("a stated grade is not normalised")
	}
	if a, b := titleKey("Data Officer (P-3)", "P-3"), titleKey("Data Officer, P 3", "P-3"); a != b {
		t.Errorf("keys differ: %q, %q", a, b)
	}
	if employerKey("The Acme Group, Inc.") != employerKey("acme") {
		t.Error("legal words count in a company name")
	}
}

func TestPhrases(t *testing.T) {
	cases := map[string][]string{
		"Senior Data Scientist (m/f/d)":            {"data scientist"},
		"Technical Officer, Health Data Systems":   {"technical officer", "health data systems"},
		"Vacancy: Economist / 260862":              {"economist"},
		"Head of Analytics - Data Platform (P-5)":  {"head of analytics", "data platform"},
		"Lead Engineer, Lead Engineer, and Intern": {"engineer"},
	}
	for title, want := range cases {
		if got := phrases(title, gradeOf(title, "")); !reflect.DeepEqual(got, want) {
			t.Errorf("phrases(%q) = %v, want %v", title, got, want)
		}
	}
}
