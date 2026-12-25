package availability

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/lamurian/caddie/internal/source"
)

// The three answers (PRD §12.3).
const (
	Open        = "open"
	Closed      = "closed"
	Unconfirmed = "unconfirmed"
)

// Result is the answer for one job.
type Result struct {
	Status   string
	Evidence string // one line naming the page or API
	Deadline string // the deadline the answer rests on, or ""
}

// Input is what is known about one job today.
type Input struct {
	// Job is what the source states now: Source, URL and Deadline
	// (YYYY-MM-DD) are read.
	Job source.Job
	// Page is the posting's page, nil when none was fetched.
	Page *Page
	// Listed means Job was just read from its source's current listing.
	Listed bool
	// Known is a deadline recorded earlier: it can only close, and only
	// when the source states none now.
	Known string
	// Pasted means Page holds text the user pasted, not a page that was
	// read: it can close a job but never open it.
	Pasted bool
	Today  string // YYYY-MM-DD
}

// Assess answers from the input alone. In order: a page that is gone,
// closing text, a past deadline, a current entry in the employer's own
// listing or API, a future deadline, else unconfirmed. A deadline of today
// has not passed. A job board never gives open.
func Assess(in Input) Result {
	where := in.where()
	if in.Page != nil && in.Page.Gone != 0 {
		return Result{Status: Closed, Evidence: fmt.Sprintf("HTTP %d from %s", in.Page.Gone, where)}
	}
	text := in.text()
	if said := closingText(text); said != "" {
		return Result{Status: Closed, Evidence: fmt.Sprintf("%s says %q", where, said)}
	}
	stated := source.Deadline(strings.ReplaceAll(text, "\n", " "))
	past := []string{in.Job.Deadline, stated}
	if in.Job.Deadline == "" && stated == "" {
		past = []string{in.Known}
	}
	for _, d := range past {
		if valid(d) && d < in.Today {
			return Result{Status: Closed, Deadline: d,
				Evidence: fmt.Sprintf("deadline %s on %s has passed", d, where)}
		}
	}
	return in.open(where, stated)
}

// open decides between open and unconfirmed once nothing closes the job.
func (in Input) open(where, stated string) Result {
	if in.Pasted {
		return Result{Status: Unconfirmed, Deadline: firstSet(in.Job.Deadline, stated),
			Evidence: "only pasted text was read; no employer page or listing confirms the job is open"}
	}
	from := in.origin()
	if from == jobBoard {
		return Result{Status: Unconfirmed, Deadline: in.Job.Deadline,
			Evidence: where + " is a job board; only the employer confirms a job is open"}
	}
	candidates := []string{stated}
	if from == employer {
		candidates = []string{in.Job.Deadline, stated}
	}
	due := ""
	for _, d := range candidates {
		if valid(d) && due == "" {
			due = d
		}
	}
	switch {
	case in.listed():
		ev := "current entry in " + where
		if due != "" {
			ev += ", deadline " + due
		}
		return Result{Status: Open, Evidence: ev, Deadline: due}
	case due != "":
		return Result{Status: Open, Evidence: fmt.Sprintf("deadline %s on %s", due, where), Deadline: due}
	case valid(in.Job.Deadline):
		return Result{Status: Unconfirmed, Deadline: in.Job.Deadline, Evidence: fmt.Sprintf(
			"only the data of %s gives a deadline (%s), and it may not be the employer's", where, in.Job.Deadline)}
	}
	return Result{Status: Unconfirmed, Evidence: "no deadline or employer listing confirms " + where}
}

func (in Input) listed() bool {
	return in.Listed || in.Page != nil && (in.Page.board() != "" || in.Page.Detail.Listed)
}

// text is the page's visible text, or a board API's description, one block
// per line.
func (in Input) text() string {
	if in.Page == nil {
		return ""
	}
	d := in.Page.Detail
	var lines []string
	for _, b := range source.Blocks(d.HTML) {
		lines = append(lines, b.Text)
	}
	return strings.TrimSpace(d.Text + "\n" + strings.Join(lines, "\n"))
}

// where names the page, API or listing the evidence comes from.
func (in Input) where() string {
	if in.Pasted {
		return "the pasted text"
	}
	if in.Page != nil {
		switch in.Page.board() {
		case source.Greenhouse:
			return "the Greenhouse API"
		case source.Lever:
			return "the Lever API"
		}
	}
	if in.Listed || in.Page != nil && in.Page.Detail.Listed {
		if in.origin() == jobBoard {
			return "the " + in.Job.Source + " listing"
		}
		return "the " + firstSet(in.Job.Company, in.Job.Source) + " job listing"
	}
	if u, err := url.Parse(in.url()); err == nil && u.Host != "" {
		return u.Host + u.Path
	}
	return "the posting"
}

type origin int

const (
	unknown  origin = iota // some web page
	employer               // the employer's own page, API or listing
	jobBoard               // an aggregator or a job site
)

// origin says who published what was read. How a page was read (board API,
// portal config) counts before the source a search remembered.
func (in Input) origin() origin {
	if in.Page != nil && (in.Page.board() != "" || in.Page.Portal != nil) {
		return employer
	}
	switch s := in.Job.Source; {
	case s == source.Adzuna || s == source.Remotive || s == source.Arbeitnow:
		return jobBoard
	case in.Listed:
		return employer
	}
	if onJobSite(in.url()) {
		return jobBoard
	}
	return unknown
}

// url is the page's URL, else the job's.
func (in Input) url() string {
	if in.Page != nil {
		return in.Page.URL
	}
	return in.Job.URL
}

func valid(date string) bool {
	_, err := time.Parse("2006-01-02", date)
	return err == nil
}

func firstSet(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
