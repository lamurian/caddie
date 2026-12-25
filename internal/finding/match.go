package finding

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/text/unicode/norm"
)

// minQuoteWords keeps a trivial quote from passing the check.
const minQuoteWords = 5

var typography = strings.NewReplacer(
	"\u2018", "'", "\u2019", "'", "\u201a", "'", "\u201b", "'", "\u2032", "'",
	"\u201c", `"`, "\u201d", `"`, "\u201e", `"`, "\u201f", `"`, "\u00ab", `"`, "\u00bb", `"`,
	"\u2010", "-", "\u2011", "-", "\u2012", "-", "\u2013", "-", "\u2014", "-", "\u2015", "-", "\u2212", "-",
	"\u00ad", "", "\u200b", "", "\u200c", "", "\u200d", "", "\ufeff", "",
)

// normalise makes two writings of the same words equal: compatibility forms,
// typographic quotes and dashes, whitespace and case.
func normalise(s string) string {
	s = typography.Replace(norm.NFKC.String(s))
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

// normaliseQuote is normalise for a quote, which may still hold HTML
// entities copied from the page source.
func normaliseQuote(s string) string { return normalise(html.UnescapeString(s)) }

// words counts the fields holding at least one letter or digit.
func words(s string) int {
	n := 0
	for _, f := range strings.Fields(s) {
		if strings.IndexFunc(f, alnum) >= 0 {
			n++
		}
	}
	return n
}

func alnum(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// contains reports whether quote occurs in text as whole words and numbers:
// "rose by 5" is not found in "rose by 50" or "rose by 5.5". Both are
// already normalised.
func contains(text, quote string) bool {
	for from := 0; ; {
		at := strings.Index(text[from:], quote)
		if at < 0 {
			return false
		}
		at += from
		if wholeAt(text, at, at+len(quote)) {
			return true
		}
		_, size := utf8.DecodeRuneInString(text[at:])
		from = at + size
	}
}

// wholeAt reports whether text[start:end] does not cut a word or number.
func wholeAt(text string, start, end int) bool {
	before, _ := utf8.DecodeLastRuneInString(text[:start])
	first, _ := utf8.DecodeRuneInString(text[start:])
	last, _ := utf8.DecodeLastRuneInString(text[:end])
	after, _ := utf8.DecodeRuneInString(text[end:])
	if alnum(before) && alnum(first) || alnum(last) && alnum(after) {
		return false
	}
	return !splitsNumber(text[:start], first, true) && !splitsNumber(text[end:], last, false)
}

// splitsNumber reports whether rest continues the digit edge of a match
// through a decimal point or thousands separator.
func splitsNumber(rest string, edge rune, before bool) bool {
	if !unicode.IsDigit(edge) || len(rest) < 2 {
		return false
	}
	sep, digit := rest[0], rest[1]
	if before {
		sep, digit = rest[len(rest)-1], rest[len(rest)-2]
	}
	return (sep == '.' || sep == ',') && digit >= '0' && digit <= '9'
}
