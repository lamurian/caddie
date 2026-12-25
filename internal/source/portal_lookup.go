package source

import "context"

// Listed reads the portal's current listing and returns the job with this
// ID or URL, if it is in it. A skipped portal must not be asked (see Skip).
func (p Portal) Listed(ctx context.Context, c Doer, id, rawURL string) (Job, bool, error) {
	if p.Job != nil {
		d, found, err := p.readJob(ctx, c, rawURL)
		d.Job.ID = id
		return d.Job, found, err
	}
	items, err := (&portalSource{p: p, client: c}).listing(ctx)
	if err != nil {
		return Job{}, false, err
	}
	for _, it := range items {
		if j, ok := p.job(it); ok && (j.ID == id || j.URL == rawURL) {
			return j, true, nil
		}
	}
	return Job{}, false, nil
}

// ReadDeadline reads a date the portal states, as its listing deadlines are
// read: a UTC timestamp is converted to deadline_tz (ADR 0029).
func (p Portal) ReadDeadline(text string) string { return p.deadline(text) }
