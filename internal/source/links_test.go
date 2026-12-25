package source

import (
	"slices"
	"testing"
)

func TestPageLinks(t *testing.T) {
	page := `<html><head><base href="https://example.org/jobs/"></head><body>
<nav><a href="/salary">Salaries</a></nav><div class="site-footer"><a href="pay">Pay</a></div>
<main><a href="tor.pdf" aria-label="Terms of reference"></a><a href="#top">Top</a><a>no href</a>
<header><a href="https://example.net/b">Benefits</a></header></main><a href="/other">Other</a></body></html>`
	got := PageLinks(page, "https://example.org/x")
	want := []Link{
		{URL: "https://example.org/salary", Text: "Salaries", Nav: true},
		{URL: "https://example.org/jobs/pay", Text: "Pay"},
		{URL: "https://example.org/jobs/tor.pdf", Text: "Terms of reference", Body: true},
		{URL: "https://example.net/b", Text: "Benefits"},
		{URL: "https://example.org/other", Text: "Other"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v", got)
	}
	got = PageLinks("&lt;p&gt;&lt;a href=&quot;/a&quot;&gt;A&lt;/a&gt;&lt;/p&gt;", "https://example.org/")
	if !slices.Equal(got, []Link{{URL: "https://example.org/a", Text: "A", Body: true}}) {
		t.Errorf("escaped: %+v", got)
	}
}

func TestMainText(t *testing.T) {
	words := "one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen " +
		"sixteen seventeen eighteen nineteen twenty"
	doc := "<header>Head</header><div id='cookie-banner'>Cookies</div><p>Intro</p><main><p>" + words + "</p></main>"
	if got := MainText(doc); got != words {
		t.Errorf("main: %q", got)
	}
	if got := MainText("<header>Head</header><p>Intro</p><main>x</main>"); got != "Intro\nx" {
		t.Errorf("short main: %q", got)
	}
}
