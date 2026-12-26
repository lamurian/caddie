package posting

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/source"
)

const pasted = "# Data Analyst (P-2)\r\nOrganisation: Initech\r\nDuty station: Geneva\r\n" +
	"Contract type: Fixed term, 1 year\r\n\r\nWe analyse data.\r\n\r\nResponsibilities\r\n• Write reports.\r\n" +
	"Requirements:\r\n- A degree in statistics.\r\nAnnual salary: CHF 90,000 - 95,000\r\n"

func save(t *testing.T, o Options, in Text) Result {
	t.Helper()
	res, err := SaveText(in, o)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestSaveText(t *testing.T) {
	o := newOptions(t, false)
	o.Client = nil // pasted text needs no request
	res := save(t, o, Text{Text: pasted})
	if res.Slug != "data-analyst-p-2-at-initech" || !res.Created || !strings.HasPrefix(res.ID, "text:") ||
		res.Availability != "unconfirmed" || len(res.Linked) != 0 {
		t.Fatalf("result = %+v", res)
	}
	p, body := readPosting(t, res.Path)
	if p.Source != "pasted" || p.URL != "" || p.Company != "Initech" || p.Location != "Geneva" || p.Grade != "P-2" ||
		p.Contract != "Fixed term, 1 year" || p.SalaryMin != 90000 || p.SalaryCurrency != "CHF" {
		t.Errorf("frontmatter = %+v", p)
	}
	want(t, body, "## Responsibilities\n\n- Write reports.\n", "## Requirements\n\n- A degree in statistics.\n")
}

// The same text is saved once; another text of the same job gets -2.
func TestSaveTextDedup(t *testing.T) {
	o := newOptions(t, false)
	res := save(t, o, Text{Text: pasted})
	again := save(t, o, Text{Text: pasted})
	if again.Created || again.Slug != res.Slug || again.ID != res.ID {
		t.Errorf("same text again: %+v", again)
	}
	other := save(t, o, Text{Text: pasted + "Another duty."})
	if !other.Created || other.Slug != res.Slug+"-2" {
		t.Errorf("another text: %+v", other)
	}
	if first := save(t, o, Text{Text: pasted}); first.ID != res.ID || first.Slug != res.Slug {
		t.Errorf("the first text again, after another: %+v", first)
	}
	log, _ := o.Store.Log()
	if e := log.Latest(); len(e) != 2 || e[0].ID != res.ID || e[0].URL != "" {
		t.Errorf("seen.jsonl = %+v", e)
	}
}

// With a URL the posting is found again by it; flags win over labels.
func TestSaveTextWithURL(t *testing.T) {
	o := newOptions(t, false)
	res := save(t, o, Text{Text: pasted, URL: plainURL, Title: "Analyst", Company: "Cyberdyne"})
	p, _ := readPosting(t, res.Path)
	if res.ID != source.ID(plainURL) || p.URL != plainURL || p.Title != "Analyst" || p.Company != "Cyberdyne" {
		t.Errorf("result %+v, %+v", res, p)
	}
	again := save(t, o, Text{Text: "Something else.", URL: plainURL})
	if again.Created || again.Slug != res.Slug {
		t.Errorf("same URL again: %+v", again)
	}
}

func TestSaveTextRefused(t *testing.T) {
	o := newOptions(t, false)
	for text, part := range map[string]string{
		"We hire.":                     "add --title and --company",
		"Title: Analyst\nWe hire.":     "add --company",
		"Company: Initech\nWe hire.":   "add --title",
		"  \n ":                        "empty",
		"\x00\x01":                     "not a UTF-8 text",
		strings.Repeat("a", MaxText+1): "over",
	} {
		if _, err := SaveText(Text{Text: text}, o); !errors.Is(err, ErrInput) || !strings.Contains(err.Error(), part) {
			t.Errorf("%.20q: %v", text, err)
		}
	}
}

// Pasted text can close a job, and a later check keeps it closed.
func TestSaveTextClosed(t *testing.T) {
	o := newOptions(t, false)
	for name, line := range map[string]string{
		"said": "We are no longer accepting applications.", "past": "Application deadline: 1 October 2026",
	} {
		in := Text{Text: "Title: " + name + "\nCompany: Initech\n" + line}
		if _, err := SaveText(in, o); !errors.Is(err, ErrClosed) {
			t.Fatalf("%s: %v", name, err)
		}
		o.Force = true
		res := save(t, o, in)
		o.Force = false
		if again := save(t, o, in); again.Created || again.Slug != res.Slug {
			t.Errorf("%s: saved twice: %+v", name, again)
		}
		checked, err := Check(context.Background(), res.Slug, o)
		if err != nil || res.Availability != "closed" || checked.Availability != "closed" ||
			!strings.Contains(checked.Evidence, "pasted text") {
			t.Errorf("%s: %+v, %+v, %v", name, res, checked, err)
		}
	}
	res := save(t, o, Text{Text: "Title: Open\nCompany: Initech\nApply by 1 December 2026"})
	p, _ := readPosting(t, res.Path)
	checked, err := Check(context.Background(), res.Slug, o)
	if err != nil || p.Deadline != "2026-12-01" || checked.Availability != "unconfirmed" {
		t.Errorf("future deadline: %+v, %+v, %v", p, checked, err)
	}
}
