package workspace

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

var isoDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// Frontmatter renders p as the "---"-fenced YAML block of PRD §12.3: every
// field in PRD order, unset values left empty (`applied_at:`), dates
// unquoted and other strings quoted only where YAML needs it.
func (p Posting) Frontmatter() []byte {
	fields := []struct{ key, val string }{
		{"slug", scalar(p.Slug)}, {"title", scalar(p.Title)}, {"company", scalar(p.Company)},
		{"url", scalar(p.URL)}, {"source", scalar(p.Source)}, {"ats", scalar(p.ATS)},
		{"ats_host", scalar(p.ATSHost)}, {"location", scalar(p.Location)},
		{"work_mode", scalar(p.WorkMode)}, {"salary_min", number(p.SalaryMin)},
		{"salary_max", number(p.SalaryMax)}, {"salary_currency", scalar(p.SalaryCurrency)},
		{"salary_period", scalar(p.SalaryPeriod)}, {"deadline", date(p.Deadline)},
		{"grade", scalar(p.Grade)}, {"contract", scalar(p.Contract)},
		{"availability", scalar(p.Availability)},
		{"availability_evidence", scalar(p.AvailabilityEvidence)}, {"checked_at", date(p.CheckedAt)},
		{"status", scalar(string(p.Status))}, {"saved_at", date(p.SavedAt)},
		{"applied_at", date(p.AppliedAt)}, {"follow_up_after", date(p.FollowUpAfter)},
		{"manual_reason", scalar(p.ManualReason)},
	}
	var b bytes.Buffer
	b.WriteString("---\n")
	for _, f := range fields {
		b.WriteString(fieldLine(f.key, f.val) + "\n")
	}
	b.WriteString("---\n")
	return b.Bytes()
}

func fieldLine(key, val string) string {
	if val == "" {
		return key + ":"
	}
	return key + ": " + val
}

// SetAvailability returns the posting file data with only its availability,
// availability_evidence and checked_at lines replaced; a missing one is
// added before status. Every other byte is kept. name is used in errors.
func SetAvailability(name string, data []byte, status, evidence, checkedAt string) ([]byte, error) {
	out, p, err := setFields(name, data, [][2]string{{"availability", scalar(status)},
		{"availability_evidence", scalar(evidence)}, {"checked_at", date(checkedAt)}})
	if err == nil && p.Availability != status {
		err = fmt.Errorf("%w: %s: availability cannot be rewritten", ErrBadPosting, name)
	}
	return out, err
}

// SetSalary is SetAvailability for the four salary lines.
func SetSalary(name string, data []byte, lowest, highest int, currency, period string) ([]byte, error) {
	out, p, err := setFields(name, data, [][2]string{{"salary_min", number(lowest)},
		{"salary_max", number(highest)}, {"salary_currency", scalar(currency)},
		{"salary_period", scalar(period)}})
	if err == nil && p.SalaryMin != lowest {
		err = fmt.Errorf("%w: %s: salary cannot be rewritten", ErrBadPosting, name)
	}
	return out, err
}

// setFields replaces the lines of the given frontmatter keys and returns the
// posting as it then reads.
func setFields(name string, data []byte, fields [][2]string) ([]byte, Posting, error) {
	if _, _, err := ParsePosting(name, data); err != nil {
		return nil, Posting{}, err
	}
	eol := "\n"
	lines := strings.SplitAfter(string(data), "\n")
	if strings.HasSuffix(lines[0], "\r\n") {
		eol = "\r\n"
	}
	var missing []string
	for _, f := range fields {
		line := fieldLine(f[0], f[1]) + eol
		if start, end := findField(lines, f[0]); start >= 0 {
			lines = slices.Replace(lines, start, end, line)
		} else {
			missing = append(missing, line)
		}
	}
	at, _ := findField(lines, "status")
	out := []byte(strings.Join(slices.Insert(lines, at, missing...), ""))
	p, _, err := ParsePosting(name, out)
	return out, p, err
}

// findField returns the lines [start, end) holding a top-level frontmatter
// key and any indented continuation; start is -1 when the key is absent.
func findField(lines []string, key string) (start, end int) {
	for i := 1; i < len(lines) && strings.TrimSpace(lines[i]) != "---"; i++ {
		if !strings.HasPrefix(lines[i], key+":") {
			continue
		}
		end = i + 1
		for end < len(lines) && strings.TrimSpace(lines[end]) != "" &&
			strings.ContainsRune(" \t", rune(lines[end][0])) {
			end++
		}
		return i, end
	}
	return -1, -1
}

// scalar renders one line of text as a YAML scalar, collapsing whitespace.
func scalar(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if s == "" {
		return ""
	}
	out, err := yaml.Marshal(s)
	if err != nil {
		return strconv.Quote(s)
	}
	return strings.TrimSuffix(string(out), "\n")
}

func number(n int) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(n)
}

func date(s string) string {
	if isoDate.MatchString(s) {
		return s
	}
	return scalar(s)
}
