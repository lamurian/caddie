package posting

import (
	"slices"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/source"
)

func TestRelevantLinks(t *testing.T) {
	const page = "https://example.org/jobs/7"
	body := func(url, text string) source.Link { return source.Link{URL: url, Text: text, Body: true} }
	chrome := func(url, text string) source.Link { return source.Link{URL: url, Text: text} }
	links := []source.Link{
		chrome("https://example.org/pay", "Our salary scales"),
		chrome("https://example.org/news.pdf", "Annual news"),             // chrome, too weak
		chrome("https://example.org/vacancy", "Vacancy"),                  // chrome, too weak
		{URL: "https://example.org/b", Text: "Benefits", Nav: true},       // navigation
		body("https://example.org/apply", "Apply for this job"),           // apply
		body("https://example.org/x", "Log in to see the salary"),         // login
		body("https://example.org/share?u=1", "Share this vacancy"),       // share
		body("https://www.linkedin.com/company/x/salary", "Salary"),       // social
		body("mailto:hr@example.org", "Terms of reference"),               // mail
		body(page+"#pay", "Salary"),                                       // the page itself
		body("https://example.org/team.jpg", "Benefits"),                  // an image
		body("https://example.org/privacy", "Privacy and pay"),            // privacy
		body("https://example.org/about", "About us"),                     // says nothing
		body("https://example.org/annex1", "Annex 1"),                     // 2
		body("https://example.org/d/JobDescription.pdf", "Download"),      // 4+1, by URL
		body("https://example.org/benefits/", "Benefits"),                 // 2
		body("http://www.example.org/benefits#top", "Staff benefits"),     // the same page
		body("https://example.org/tor", "Terms of Reference"),             // 4
		body("https://example.org/info.pdf", "Information note"),          // 1
		body("https://example.org/more", "More information about paypal"), // 1
	}
	var got []string
	for _, l := range relevantLinks(links, page) {
		got = append(got, strings.TrimPrefix(l.URL, "https://example.org/"))
	}
	want := []string{"d/JobDescription.pdf", "tor", "annex1", "benefits/", "info.pdf"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	// An applicant tracking system serves the document from under /apply/.
	ats := []source.Link{body("https://ats.example.com/apply/TransferFile.ashx?d=x", "ToR Team 2027.pdf"),
		body("https://ats.example.com/jobs/7/apply", "Full description")}
	if got := relevantLinks(ats, page); len(got) != 1 || got[0] != ats[0] {
		t.Errorf("document under /apply/: %+v", got)
	}
	got = nil
	for _, l := range relevantLinks(links[:2], page) {
		got = append(got, l.URL)
	}
	if !slices.Equal(got, []string{"https://example.org/pay"}) {
		t.Errorf("strong chrome link: %q", got)
	}
}
