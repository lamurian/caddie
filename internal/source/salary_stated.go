package source

import (
	"regexp"
	"strings"
)

// A salary is only taken from free text that leaves no doubt: an amount with
// a currency on a line about salary, and only one such figure in the text.
const (
	currencyExpr = `(?:US\$|USD|EUR|GBP|CHF|CAD|AUD|NZD|DKK|SEK|NOK|SGD|\$|€|£)`
	amountExpr   = `(?:\d{1,3}(?:[,. \x{00a0}]\d{3})+|\d+(?:\.\d+)?)(?:\s?[kK]\b)?`
	moneyExpr    = `(` + currencyExpr + `)?\s?(` + amountExpr + `)(?:\s?(` + currencyExpr + `))?`
)

var (
	statedMoney = regexp.MustCompile(moneyExpr + `(?:\s?(?:-|–|—|\bto\b|\band\b)\s?` + moneyExpr + `)?`)
	salaryCue   = regexp.MustCompile(`(?i)\b(?:salary|salaries|remuneration|pay range|pay scale|` +
		`base pay|annual pay|compensation)\b`)
	otherMoney = regexp.MustCompile(`(?i)\b(?:allowances?|bonus|budget|revenue|fund(?:ing|s)?|grants?)\b`)
)

var currencyNames = map[string]string{"US$": "USD", "$": "USD", "€": "EUR", "£": "GBP"}

// cueLine is the longest line that, as a heading, speaks for the next one.
const cueLine = 40

// StatedSalaries lists the distinct salaries text states, one block per
// line. A caller must not choose among several.
func StatedSalaries(text string) []Salary {
	var out []Salary
	seen := map[Salary]bool{}
	heading := false
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		cued := salaryCue.MatchString(line)
		if (cued || heading) && !otherMoney.MatchString(line) {
			for _, s := range lineSalaries(line) {
				if !seen[s] {
					seen[s] = true
					out = append(out, s)
				}
			}
		}
		heading = cued && len(line) <= cueLine && !strings.ContainsAny(line, "0123456789")
	}
	return out
}

func lineSalaries(line string) []Salary {
	var out []Salary
	for _, m := range statedMoney.FindAllStringSubmatch(line, -1) {
		if s, ok := statedSalary(line, m); ok {
			out = append(out, s)
		}
	}
	return out
}

// statedSalary reads one match: currency, amount, currency, and the same
// again for the upper end of a range.
func statedSalary(line string, m []string) (Salary, bool) {
	currency := strings.ToUpper(firstNonEmpty(m[1], m[3], m[4], m[6]))
	if currency == "" {
		return Salary{}, false
	}
	if code, ok := currencyNames[currency]; ok {
		currency = code
	}
	s := Salary{Min: statedAmount(m[2]), Max: statedAmount(m[2]), Currency: currency}
	if m[5] != "" {
		s.Max = statedAmount(m[5])
	}
	s.Period = statedPeriod(strings.ToLower(line), s.Max)
	ok := s.Min > 0 && s.Max >= s.Min && s.Period != "" && (s.Min >= 1000 || s.Period == "hour")
	return s, ok
}

func statedAmount(s string) int {
	thousands := strings.HasSuffix(s, "k") || strings.HasSuffix(s, "K")
	s = strings.TrimSpace(strings.TrimRight(s, "kK"))
	return parseAmount(strings.ReplaceAll(s, "\u00a0", ""), thousands)
}

var periodWords = []struct {
	period string
	words  *regexp.Regexp
}{
	{"hour", regexp.MustCompile(`\bhour(?:ly)?\b|/hr\b`)},
	{"month", regexp.MustCompile(`\bmonth(?:ly)?\b`)},
	{"year", regexp.MustCompile(`\b(?:year(?:ly)?|annual(?:ly)?|annum)\b|/yr\b|\bp\.a\.`)},
}

// statedPeriod is the period the line states; without one, only an amount of
// 10,000 or more is taken as yearly.
func statedPeriod(lower string, amount int) string {
	for _, p := range periodWords {
		if p.words.MatchString(lower) {
			return p.period
		}
	}
	if amount >= 10000 {
		return "year"
	}
	return ""
}
