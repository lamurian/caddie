package document

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestParseEmailName(t *testing.T) {
	for _, kind := range []string{"enquiry", "application", "follow-up", "thank-you", "negotiation"} {
		slug, got, err := ParseEmailName("senior-data-scientist-at-acme-" + kind + ".md")
		if slug != "senior-data-scientist-at-acme" || got != kind || err != nil {
			t.Errorf("%s: %q %q %v", kind, slug, got, err)
		}
	}
	// A slug may itself end in a kind word.
	if slug, kind, err := ParseEmailName("clerk-application-thank-you.md"); slug != "clerk-application" ||
		kind != "thank-you" || err != nil {
		t.Errorf("got %q %q %v", slug, kind, err)
	}
	for _, name := range []string{"acme.md", "acme-reminder.md", "follow-up.md", "-enquiry.md",
		"acme-up.md", "acme-enquiry.txt", "README.md"} {
		_, _, err := ParseEmailName(name)
		if !errors.Is(err, ErrKind) ||
			!strings.Contains(err.Error(), "enquiry|application|follow-up|thank-you|negotiation") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestVerifyEmailSubject(t *testing.T) {
	src := Sources{Targets: []string{"Acme", "Senior Data Scientist"}}
	cases := []struct {
		name, doc string
		claims    int
		bad       []Claim
	}{
		{"label is no claim", "Subject: Application at Acme\n\nHello,\n", 1, []Claim{}},
		{"first word as in body", "\nsubject: Following up\nHello,\n", 0, []Claim{}},
		{"subject is checked", "Subject: Your role at Globex, 2019\n\nHello,\n", 2,
			[]Claim{{Line: 1, Kind: KindDate, Text: "2019"}, {Line: 1, Kind: KindTerm, Text: "Globex"}}},
		{"body after subject", "Subject: Hello\nDear Hiring Manager,\nI know Globex.\n", 1,
			[]Claim{{Line: 3, Kind: KindTerm, Text: "Globex"}}},
		{"only the first line", "Hello,\n\nSubject: Acme\n", 1, []Claim{}},
		{"empty", "", 0, []Claim{}},
	}
	for _, c := range cases {
		r := VerifyEmail([]byte(c.doc), src)
		if r.Claims != c.claims || !reflect.DeepEqual(r.Untraceable, c.bad) {
			t.Errorf("%s: %+v", c.name, r)
		}
	}
}

func TestVerifyEmailPay(t *testing.T) {
	doc := []byte("I would like EUR 95,000 rather than 75000.\n")
	pay := Pay{Min: 75000, Max: 95000, Currency: "EUR"}
	if r := VerifyEmail(doc, Sources{Pay: pay}); !r.OK() || r.Claims != 3 {
		t.Errorf("with pay: %+v", r)
	}
	if r := VerifyEmail(doc, Sources{}); len(r.Untraceable) != 3 {
		t.Errorf("without pay: %+v", r)
	}
	other := []byte("I would like USD 96,000, not 0.\n")
	if r := VerifyEmail(other, Sources{Pay: Pay{Max: 95000, Currency: "EUR"}}); len(r.Untraceable) != 3 {
		t.Errorf("other figures: %+v", r)
	}
}
