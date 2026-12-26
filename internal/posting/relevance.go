package posting

import (
	"cmp"
	"net/url"
	"path"
	"slices"
	"strings"
	"unicode"

	"github.com/lamurian/caddie/internal/source"
)

// maxLinked is how many linked pages are read, one hop only.
const maxLinked = 5

// bodyBonus lifts a link in the posting's text above one in the chrome.
const bodyBonus = 3

// linkWords score a link by what its text or URL says it leads to.
var linkWords = []struct {
	score   int
	phrases []string
}{
	{4, []string{"full description", "job description", "full job description", "jobdescription", "full vacancy",
		"full advert", "vacancy notice", "vacancy announcement", "terms of reference", "position description",
		"post description", "job profile", "job specification", "person specification"}},
	{3, []string{"salary", "salaries", "pay", "compensation", "remuneration"}},
	{2, []string{"benefits", "entitlements", "allowances", "annex", "annexe", "annexes", "appendix",
		"conditions", "tor", "tors"}},
	{1, []string{"vacancy", "job details", "further details", "further information", "more information"}},
}

// skipWords mark a link that is never followed, whatever else it says.
var skipWords = []string{"login", "log in", "logon", "sign in", "signin", "sign up", "signup", "register",
	"share", "tweet", "subscribe", "job alert", "job alerts", "search", "privacy", "cookie", "cookies",
	"terms of use", "terms and conditions", "fraud", "accessibility", "unsubscribe", "gender pay gap"}

// applyWords skip a link by its words or the end of its URL only: applicant
// tracking systems serve documents from paths under /apply/.
var applyWords = []string{"apply", "application"}

var socialHosts = []string{"facebook.com", "twitter.com", "x.com", "linkedin.com", "instagram.com",
	"youtube.com", "youtu.be", "whatsapp.com", "wa.me", "t.me", "telegram.me", "reddit.com", "tiktok.com",
	"threads.net", "bsky.app"}

var skipExtensions = []string{".jpg", ".jpeg", ".png", ".gif", ".svg", ".webp", ".mp3", ".mp4", ".zip",
	".css", ".js", ".ico", ".xml", ".ics"}

// relevantLinks picks the pages worth reading from a posting at pageURL: the
// best score first, then document order, each URL once, at most maxLinked.
func relevantLinks(links []source.Link, pageURL string) []source.Link {
	type ranked struct {
		link source.Link
		rank int
	}
	var all []ranked
	at := map[string]int{}
	for _, l := range links {
		rank, key := rankLink(l)
		if rank == 0 || key == linkKey(pageURL) {
			continue
		}
		if i, ok := at[key]; ok {
			all[i].rank = max(all[i].rank, rank)
			continue
		}
		at[key] = len(all)
		all = append(all, ranked{l, rank})
	}
	slices.SortStableFunc(all, func(a, b ranked) int { return cmp.Compare(b.rank, a.rank) })
	out := []source.Link{}
	for _, r := range all[:min(len(all), maxLinked)] {
		out = append(out, r.link)
	}
	return out
}

// rankLink is 0 for a link not to follow; key identifies its page.
func rankLink(l source.Link) (rank int, key string) {
	u, err := url.Parse(l.URL)
	if err != nil || l.Nav || !followable(u) {
		return 0, ""
	}
	texts := []string{words(l.Text), words(u.Path + " " + u.RawQuery)}
	end := []string{texts[0], words(path.Base(u.Path))}
	if says(texts, skipWords) || says(end, applyWords) {
		return 0, ""
	}
	score := 0
	for _, w := range linkWords {
		if says(texts, w.phrases) {
			score = w.score
			break
		}
	}
	// A PDF counts once, whether the URL or the words say it is one.
	if strings.EqualFold(path.Ext(u.Path), ".pdf") || says(texts[:1], []string{"pdf"}) {
		score++
	}
	switch {
	case l.Body && score > 0:
		return score + bodyBonus, linkKey(l.URL)
	case score > 1:
		return score, linkKey(l.URL)
	}
	return 0, ""
}

func followable(u *url.URL) bool {
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	social := slices.ContainsFunc(socialHosts, func(d string) bool { return host == d || strings.HasSuffix(host, "."+d) })
	return host != "" && !social && !slices.Contains(skipExtensions, strings.ToLower(path.Ext(u.Path)))
}

// linkKey ignores what does not change the page: scheme, host case, "www.",
// a final slash and the fragment.
func linkKey(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	return strings.TrimPrefix(strings.ToLower(u.Host), "www.") + strings.TrimRight(u.Path, "/") + "?" + u.RawQuery
}

// words is s as lower-case words between spaces. "JobDescription" is two
// words, "ToR" one: a capital starts a word when a small letter is on both
// sides of it.
func words(s string) string {
	runes := []rune(s)
	var b strings.Builder
	b.WriteByte(' ')
	for i, r := range runes {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			b.WriteByte(' ')
			continue
		}
		if i > 0 && i+1 < len(runes) && unicode.IsUpper(r) && unicode.IsLower(runes[i-1]) &&
			unicode.IsLower(runes[i+1]) {
			b.WriteByte(' ')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return " " + strings.Join(strings.Fields(b.String()), " ") + " "
}

func says(texts, phrases []string) bool {
	return slices.ContainsFunc(phrases, func(p string) bool {
		return slices.ContainsFunc(texts, func(t string) bool { return strings.Contains(t, " "+p+" ") })
	})
}
