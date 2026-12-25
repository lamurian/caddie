package similar

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

// employer is where the seed's employer lists its openings.
type employer struct {
	portal *source.Portal
	board  *source.BoardRef
	names  []string // employerKey of every way it is written
}

func (e employer) is(company string) bool { return slices.Contains(e.names, employerKey(company)) }

// findEmployer matches the seed to a config in portals/ (by URL, source or
// name) and to a Greenhouse or Lever board (by URL, or a configured board
// named like the company).
func findEmployer(s Seed, portals []source.Portal, o Options) employer {
	e := employer{names: []string{employerKey(s.Company)}}
	if p, ok := employerPortal(s, portals); ok {
		e.portal = &p
		e.names = append(e.names, employerKey(p.Name), employerKey(p.Org))
	}
	if b, ok := employerBoard(s, o); ok {
		e.board = &b
	}
	e.names = slices.DeleteFunc(e.names, func(n string) bool { return n == "" })
	return e
}

func employerPortal(s Seed, portals []source.Portal) (source.Portal, bool) {
	if p, _, ok := source.PortalFor(portals, s.url); ok {
		return p, true
	}
	key := employerKey(s.Company)
	for _, p := range portals {
		if s.source == p.SourceName() || key != "" && (key == employerKey(p.Name) || key == employerKey(p.Org)) {
			return p, true
		}
	}
	return source.Portal{}, false
}

func employerBoard(s Seed, o Options) (source.BoardRef, bool) {
	if b, ok := source.BoardOf(s.url); ok {
		return b, true
	}
	key := employerKey(s.Company)
	lists := map[string][]string{source.Greenhouse: o.Prefs.Sources.GreenhouseBoards,
		source.Lever: o.Prefs.Sources.LeverBoards}
	for _, name := range []string{source.Greenhouse, source.Lever} {
		for _, board := range lists[name] {
			if key != "" && employerKey(board) == key {
				return source.BoardRef{Source: name, Board: board}, true
			}
		}
	}
	return source.BoardRef{}, false
}

// open returns the employer's own sources, and notices for what is not read.
func (e employer) open(company string, c source.Doer) ([]source.Source, []string) {
	var srcs []source.Source
	var notices []string
	if e.portal != nil {
		s, notice := e.portal.Open(c)
		if s != nil {
			srcs = append(srcs, s)
		} else {
			notices = append(notices, notice)
		}
	}
	if e.board != nil {
		srcs = append(srcs, e.board.Open(c))
	}
	if e.portal == nil && e.board == nil {
		notices = append(notices, fmt.Sprintf("employer: no config in portals/ and no Greenhouse or Lever "+
			"board known for %q; only the enabled sources are read", company))
	}
	return srcs, notices
}

// enabled returns the sources of preferences.yml without the employer's,
// which are already read.
func (e employer) enabled(o Options) ([]source.Source, []string, error) {
	prefs := o.Prefs.Sources
	orgs := prefs.Portals
	if e.portal != nil {
		orgs = without(orgs, e.portal.Org)
	}
	if e.board != nil && e.board.Source == source.Greenhouse {
		prefs.GreenhouseBoards = without(prefs.GreenhouseBoards, e.board.Board)
	}
	if e.board != nil && e.board.Source == source.Lever {
		prefs.LeverBoards = without(prefs.LeverBoards, e.board.Board)
	}
	portals, missing, err := source.LoadPortals(o.Layout.Dir(workspace.DirPortals), orgs)
	if err != nil {
		return nil, nil, err
	}
	srcs, notices := source.Build(prefs, o.Keys, o.Client, portals)
	return srcs, append(notices, missing...), nil
}

func without(list []string, item string) []string {
	return slices.DeleteFunc(slices.Clone(list), func(s string) bool { return strings.EqualFold(s, item) })
}

// found is one job as a source gave it.
type found struct {
	job  source.Job
	same bool // the seed's employer's
}

// gather reads the employer's sources, then the enabled ones. A failing
// source is a notice; only when all fail is it an error.
func gather(ctx context.Context, s Seed, e employer, o Options) ([]found, []string, error) {
	own, notices := e.open(s.Company, o.Client)
	rest, skipped, err := e.enabled(o)
	if err != nil {
		return nil, nil, err
	}
	notices = append(notices, skipped...)
	var all []found
	failed := 0
	for i, src := range append(own, rest...) {
		// Only these two search on their server; the others give their
		// whole listing, which is scored here.
		var terms []string
		if src.Name() == source.Adzuna || src.Name() == source.Remotive {
			terms = phrases(s.Title, s.Grade)
		}
		jobs, said, ok := source.Collect(ctx, src, terms)
		notices = append(notices, said...)
		if !ok {
			failed++
		}
		for _, j := range jobs {
			all = append(all, found{job: j, same: i < len(own) || e.is(j.Company)})
		}
	}
	if total := len(own) + len(rest); total > 0 && failed == total {
		return nil, notices, fmt.Errorf("%w: every source failed: %s", source.ErrFetch, strings.Join(notices, "; "))
	}
	return all, notices, nil
}
