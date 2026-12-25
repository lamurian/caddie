package availability

import (
	"regexp"
	"strings"
)

const (
	jobNoun = `(?:job (?:posting|opening|advert(?:isement)?|vacancy)|job|position|vacancy|role|posting|` +
		`opening|opportunity|requisition|advert(?:isement)?)`
	subject = `\b(?:this|the) ` + jobNoun + `(?: (?:you are|you're) looking for)?`
)

// closingPatterns state, in the present or past, that applying is over.
// "will be closed" and "may be filled" match none of them.
var closingPatterns = []*regexp.Regexp{
	regexp.MustCompile(`no longer accept(?:ing|s) (?:new |any |further )?applications`),
	// "is filled" alone describes rolling recruitment, so it is not read.
	regexp.MustCompile(subject + ` (?:(?:is|has been|was) (?:now )?` +
		`(?:closed|expired|no longer (?:available|open|active))|(?:is now|has been|was) filled)`),
	// Not "this role has closed ten deals": a clause end must follow.
	regexp.MustCompile(subject + ` has (?:now )?(?:closed|expired)(?:$|,| on\b| for applications\b)`),
	regexp.MustCompile(`\bapplications (?:for (?:this |the )` + jobNoun + ` )?` +
		`(?:are|have|have been) (?:now )?closed`),
	regexp.MustCompile(`\bapplication (?:period|window|deadline)(?: for this ` + jobNoun + `)? ` +
		`(?:is|has) (?:now )?(?:closed|passed|expired)`),
	regexp.MustCompile(`\bdeadline (?:for (?:applications|this ` + jobNoun + `) )?has (?:now )?passed`),
}

var (
	// badge is a whole line that is a status label.
	badge = regexp.MustCompile(`^(?:applications? closed|closed for applications|` +
		`(?:this )?(?:job|position|vacancy) (?:closed|filled))[.!]?$`)
	// conditional words make the sentence about some other time.
	conditional = regexp.MustCompile(`\b(?:if|when|whenever|once|after|until|unless|before|whether|` +
		`as soon as|in case)\b`)
	// narrowed is what may not follow: it limits or postpones the closing.
	narrowed = regexp.MustCompile(`^(?:-| (?:to|by|via|through|from|if|when|once|after|until|unless)\b)`)
	sentence = regexp.MustCompile(`[.!?;]+(?:\s+|$)`)
)

// closingText returns the words with which text (one block per line) says
// the job is closed, or "".
func closingText(text string) string {
	text = strings.ToLower(strings.ReplaceAll(text, "’", "'"))
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if m := badge.FindString(line); m != "" {
			return strings.TrimRight(m, ".!")
		}
		start := 0
		for _, end := range append(sentence.FindAllStringIndex(line, -1), []int{len(line), len(line)}) {
			question := strings.HasPrefix(line[end[0]:], "?")
			if said := inSentence(line[start:end[0]]); said != "" && !question {
				return said
			}
			start = end[1]
		}
	}
	return ""
}

func inSentence(s string) string {
	for _, p := range closingPatterns {
		m := p.FindStringIndex(s)
		if m == nil || conditional.MatchString(s[:m[0]]) || partOfWord(s[m[1]:]) ||
			narrowed.MatchString(s[m[1]:]) {
			continue
		}
		return strings.TrimRight(s[m[0]:m[1]], ",")
	}
	return ""
}

// partOfWord reports whether the match stopped inside a longer word.
func partOfWord(rest string) bool {
	return rest != "" && (rest[0] >= 'a' && rest[0] <= 'z' || rest[0] == '_')
}
