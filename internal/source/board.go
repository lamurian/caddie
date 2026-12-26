package source

import (
	"net/url"
	"strings"
)

// BoardRef names one company board: Greenhouse or Lever, and its slug.
type BoardRef struct {
	Source, Board string
	EU            bool // jobs.eu.lever.co: the board lives on Lever's EU API
}

// BoardOf is the company board a posting URL belongs to.
func BoardOf(rawURL string) (BoardRef, bool) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return BoardRef{}, false
	}
	r, ok := parseRef(u)
	if !ok {
		return BoardRef{}, false
	}
	return BoardRef{Source: r.source, Board: r.board, EU: strings.EqualFold(u.Hostname(), "jobs.eu.lever.co")}, true
}

// Open returns the source that lists this one board.
func (r BoardRef) Open(c Doer) Source {
	if r.Source == Lever {
		return &lever{client: c, boards: []string{r.Board}, eu: r.EU}
	}
	return &greenhouse{client: c, boards: []string{r.Board}}
}
