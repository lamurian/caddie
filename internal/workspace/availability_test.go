package workspace

import (
	"errors"
	"os"
	"strings"
	"testing"
)

// Only the three fields change: comments, order, CRLF and body stay.
func TestSetAvailability(t *testing.T) {
	in := "---\r\nslug: x\r\n# note\r\navailability: open\r\navailability_evidence: >-\r\n  two\r\n  lines\r\n" +
		"checked_at: 2026-01-01\r\ngrade: P-3 # keep\r\nstatus: saved\r\n---\r\nbody\r\nstatus: body\r\n"
	got, err := SetAvailability("x.md", []byte(in), "closed", "HTTP 404 from a: gone", "2026-10-28")
	want := "---\r\nslug: x\r\n# note\r\navailability: closed\r\n" +
		"availability_evidence: 'HTTP 404 from a: gone'\r\nchecked_at: 2026-10-28\r\n" +
		"grade: P-3 # keep\r\nstatus: saved\r\n---\r\nbody\r\nstatus: body\r\n"
	if err != nil || string(got) != want {
		t.Errorf("err %v, got:\n%q\nwant:\n%q", err, got, want)
	}
	if _, err := SetAvailability("x.md", []byte("no frontmatter"), "open", "", ""); !errors.Is(err, ErrBadPosting) {
		t.Errorf("bad file: %v", err)
	}
}

// A posting written before availability existed still parses.
func TestParseOlderPosting(t *testing.T) {
	name := "../../testdata/postings/lead-biostatistician-at-globex.md"
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	p, _, err := ParsePosting(name, data)
	if err != nil || p.Availability != "" || p.Grade != "" || strings.Contains(string(data), "availability") {
		t.Errorf("%+v, %v", p, err)
	}
}
