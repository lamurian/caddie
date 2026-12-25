package availability

import (
	"net/url"
	"slices"
	"strings"

	"golang.org/x/net/publicsuffix"
)

// Sites that list other employers' jobs: what they say about a deadline does
// not confirm that the employer still hires.
var (
	// jobSiteNames are matched under any public suffix (indeed.co.uk).
	jobSiteNames = []string{
		"adzuna", "arbeitnow", "glassdoor", "indeed", "linkedin", "monster", "remotive", "stepstone",
	}
	// jobSiteDomains are matched with their subdomains.
	jobSiteDomains = []string{
		"academictransfer.com",
		"devex.com",
		"devnetjobs.org",
		"eurobrussels.com",
		"eurojobs.com",
		"euraxess.ec.europa.eu",
		"impactpool.org",
		"jobs.ac.uk",
		"jooble.org",
		"nature.com", // Nature Careers
		"reliefweb.int",
		"simplyhired.com",
		"talent.com",
		"uncareer.net",
		"unjobnet.org",
		"unjobs.org",
		"ziprecruiter.com",
	}
)

// onJobSite reports whether rawURL is on a job board or aggregator. Only the
// domain someone registered counts, never a label an owner chose for a
// subdomain.
func onJobSite(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if slices.ContainsFunc(jobSiteDomains, func(d string) bool {
		return host == d || strings.HasSuffix(host, "."+d)
	}) {
		return true
	}
	domain, err := publicsuffix.EffectiveTLDPlusOne(host)
	if err != nil {
		return false
	}
	name, _, _ := strings.Cut(domain, ".")
	return slices.Contains(jobSiteNames, name)
}
