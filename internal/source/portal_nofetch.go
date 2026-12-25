package source

import (
	"slices"
	"strings"
)

// checkNoFetch keeps a no_fetch config consistent: `similar` skips it, and it
// offers no page for `finding add` to fetch.
func (p Portal) checkNoFetch() *problem {
	switch {
	case !p.NoFetch:
		return nil
	case strings.TrimSpace(p.SkipReason) == "":
		return &problem{"no_fetch", "needs a skip_reason saying why"}
	case len(p.Research) > 0:
		return &problem{"research", "not allowed with no_fetch: those pages are read by hand"}
	}
	return nil
}

// NoFetchDomains lists the domains of the portals whose terms forbid
// automated collection: their hosts without a leading "www.". Subdomains of
// a listed domain are covered too.
func NoFetchDomains(portals []Portal) []string {
	var domains []string
	for _, p := range portals {
		if !p.NoFetch {
			continue
		}
		for _, h := range p.Hosts() {
			if d := strings.TrimPrefix(h, "www."); !slices.Contains(domains, d) {
				domains = append(domains, d)
			}
		}
	}
	return domains
}
