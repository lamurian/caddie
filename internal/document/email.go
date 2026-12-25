package document

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// EmailNegotiation is the one email kind that may quote the posting's pay.
const EmailNegotiation = "negotiation"

// emailKinds are the emails Caddie verifies (PRD §6.4).
var emailKinds = []string{"enquiry", "application", "follow-up", "thank-you", EmailNegotiation}

var verifySubjectRe = regexp.MustCompile(`(?i)^\s*subject:`)

// ParseEmailName splits the file name of an email draft,
// "<slug>-<kind>.md". Slugs and kinds both hold hyphens, so it matches a
// known kind at the end. Anything else wraps ErrKind.
func ParseEmailName(file string) (slug, kind string, err error) {
	if name, isDoc := strings.CutSuffix(file, ".md"); isDoc {
		for _, k := range emailKinds {
			if s, ok := strings.CutSuffix(name, "-"+k); ok && s != "" {
				return s, k, nil
			}
		}
	}
	return "", "", fmt.Errorf("%w: email %q: want emails/<slug>-<kind>.md, kind %s",
		ErrKind, file, strings.Join(emailKinds, "|"))
}

// VerifyEmail is Verify for an email, whose first line may be
// "Subject: …": its text is checked like a body line, and the word
// "Subject" is not a claim.
func VerifyEmail(doc []byte, src Sources) Report { return verify(doc, src, true) }

// subject checks the "Subject:" line when it is the first non-blank line
// from i on, and returns the next line to check.
func (v *verifier) subject(i int) int {
	first := i
	for first < len(v.lines) && strings.TrimSpace(v.lines[first]) == "" {
		first++
	}
	if first == len(v.lines) {
		return i
	}
	label := verifySubjectRe.FindString(v.lines[first])
	if label == "" {
		return i
	}
	v.add(v.c.checkProse(first+1, strings.TrimSpace(v.lines[first][len(label):]), true))
	return first + 1
}

// Pay is the posting's own salary fields; zero values are unset.
type Pay struct {
	Min, Max int
	Currency string
}

// addPay lets a draft quote the posting's salary figures and currency,
// and nothing else about pay.
func (c *verifyCorpus) addPay(p Pay) {
	for _, n := range []int{p.Min, p.Max} {
		if n > 0 {
			c.numbers[strconv.Itoa(n)] = true
		}
	}
	if p.Currency != "" {
		c.targets = append(c.targets, verifyPhrases(p.Currency)...)
	}
}
