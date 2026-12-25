package availability

import (
	"testing"

	"github.com/lamurian/caddie/internal/source"
)

// A deadline on an aggregator's page never confirms the job is open, but a
// passed one still closes it. An employer's own page stays open.
func TestAggregatorDeadline(t *testing.T) {
	cases := []struct{ url, deadline, want string }{
		{"https://unjobs.org/vacancies/1", "1 December 2026", Unconfirmed},
		{"https://reliefweb.int/job/1", "1 December 2026", Unconfirmed},
		{"https://unjobs.org/vacancies/1", "1 October 2026", Closed},
		{"https://reliefweb.int/job/1", "1 October 2026", Closed},
		{"https://careers.example.org/jobs/1", "1 December 2026", Open},
	}
	for _, c := range cases {
		got := Assess(Input{Today: today, Job: job(source.Web, ""),
			Page: page(c.url, source.Detail{Text: "Closing date: " + c.deadline})})
		if got.Status != c.want {
			t.Errorf("%s, deadline %s: %+v, want %s", c.url, c.deadline, got, c.want)
		}
	}
}

func TestOnJobSite(t *testing.T) {
	sites := []string{
		"unjobs.org", "www.unjobnet.org", "uncareer.net", "reliefweb.int", "www.devex.com",
		"impactpool.org", "devnetjobs.org", "www.eurobrussels.com", "eurojobs.com",
		"www.academictransfer.com", "www.jobs.ac.uk", "euraxess.ec.europa.eu", "www.nature.com",
		"www.stepstone.de", "stepstone.be", "www.monster.co.uk", "monster.com",
		"www.ziprecruiter.com", "nl.jooble.org", "talent.com", "www.simplyhired.com",
		"nl.linkedin.com", "uk.indeed.com", "indeed.co.uk", "www.glassdoor.de",
		"www.adzuna.com.au", "remotive.com", "www.arbeitnow.com", "UNJOBS.ORG.",
	}
	for _, h := range sites {
		if !onJobSite("https://" + h + "/j") {
			t.Errorf("%s: not a job site", h)
		}
	}
	others := []string{
		"careers.example.org", "indeed.example.org", "monster.example.com", "talent.example.org",
		"linkedin.example.org", "unjobs.org.example.com", "notunjobs.org", "ec.europa.eu",
		"careers.europa.eu", "careers.un.org", "talent.io", "localhost",
	}
	for _, h := range others {
		if onJobSite("https://" + h + "/j") {
			t.Errorf("%s: taken for a job site", h)
		}
	}
}
