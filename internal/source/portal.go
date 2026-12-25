package source

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// portalSource searches one organisation portal (ADR 0019): one request to
// its listing (or up to `pages`, ADR 0028), items extracted by CSS selector
// or JSON path.
type portalSource struct {
	p      Portal
	client Doer
}

func (s *portalSource) Name() string { return s.p.SourceName() }

// Search fetches the listing and keeps the items whose title matches a
// term. Listings have no description, so only the title is searched, as on
// company boards (ADR 0018).
func (s *portalSource) Search(ctx context.Context, terms []string) ([]Job, error) {
	items, err := s.listing(ctx)
	if err != nil {
		return nil, err
	}
	jobs := []Job{}
	for _, it := range items {
		if !matches(terms, it["title"]) {
			continue
		}
		if j, ok := s.p.job(it); ok {
			jobs = append(jobs, j)
		}
	}
	return jobs, nil
}

// job normalises one item. The URL is the item's, else detail_url with its
// id; an item with neither is dropped. The native ID is the item's id, else
// the {id} detail_url captures from the URL, else a hash of the URL.
func (p Portal) job(it portalItem) (Job, bool) {
	link := it["url"]
	if link == "" && it["id"] != "" && p.DetailURL != "" {
		link = p.detailFor(it["id"])
	}
	if link == "" {
		return Job{}, false
	}
	native := it["id"]
	if native == "" {
		native, _ = p.Matches(link)
	}
	j := Job{
		ID: PortalJobID(p, native, link), Source: p.SourceName(),
		Title: it["title"], Company: p.Name, URL: link, Location: it["location"],
		WorkMode: WorkMode(it["location"], it["title"]), Deadline: p.deadline(it["deadline"]),
	}
	// A salary field often holds a grade ("P-3"): keep only an amount
	// stated with a currency or a pay period.
	if s := ParseSalary(it["salary"]); s.Currency != "" || s.Period != "" {
		s.apply(&j)
	}
	return j, true
}

// detailFor fills detail_url's {id}, escaped for the query when {id} is in
// it and for the path otherwise, and drops a trailing /{slug} (ADR 0031).
func (p Portal) detailFor(id string) string {
	esc := url.PathEscape
	if q := strings.Index(p.DetailURL, "?"); q >= 0 && q < strings.Index(p.DetailURL, "{id}") {
		esc = url.QueryEscape
	}
	return strings.ReplaceAll(strings.TrimSuffix(p.DetailURL, slugSuffix), "{id}", esc(id))
}

// Open returns the source that reads the portal's listing. A skipped portal
// (js_rendered or skip_reason) is never read: the notice says why.
func (p Portal) Open(c Doer) (Source, string) {
	if reason, skipped := p.Skip(); skipped {
		return nil, fmt.Sprintf("%s: skipped: %s (see portals/%s.yml notes)", p.SourceName(), reason, p.Org)
	}
	return &portalSource{p: p, client: c}, ""
}

// portalSources turns the loaded portals into sources; a skipped one is a
// notice.
func portalSources(portals []Portal, c Doer) ([]Source, []string) {
	var srcs []Source
	var notices []string
	for _, p := range portals {
		s, notice := p.Open(c)
		if s == nil {
			notices = append(notices, notice)
			continue
		}
		srcs = append(srcs, s)
	}
	return srcs, notices
}
