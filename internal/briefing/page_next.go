package briefing

import (
	"fmt"
	"time"

	"github.com/lamurian/caddie/internal/availability"
)

func (p *page) next(in inputs, d Decision, texts map[string]string) {
	p.heading("Next step")
	p.add("- %s", actBy(in))
	p.add("- Documents required (agent's note): %s", slot("documents", texts))
	p.add("- Whom to ask (agent's note): %s", slot("contact", texts))
	switch d.Verdict {
	case Apply:
		p.add("- Then: prepare your CV and letter. Start with `caddie answers show --for %s`.", in.Slug)
	case AskFirst:
		p.add("- Then: settle what is not known, rerun `caddie fit %s --table -` and `caddie brief %s`.",
			in.Slug, in.Slug)
	default:
		p.add("- Then: look for something like it: `caddie similar %s`.", in.Slug)
	}
}

// actBy is the date to act by, from the deadline.
func actBy(in inputs) string {
	if status, _ := in.opening(); status == availability.Closed {
		return "Act by: no date; the job is closed."
	}
	deadline, err := time.Parse(time.DateOnly, in.posting.Deadline)
	if err != nil {
		return fmt.Sprintf("Act by: no deadline to go by. See if it is still open: `caddie posting check %s`.", in.Slug)
	}
	days := int(deadline.Sub(in.today).Hours() / 24)
	left := fmt.Sprintf("%d days left", days)
	switch days {
	case 0:
		left = "that is today"
	case 1:
		left = "1 day left"
	}
	return fmt.Sprintf("Act by: **%s**, the deadline (%s).", in.posting.Deadline, left)
}
