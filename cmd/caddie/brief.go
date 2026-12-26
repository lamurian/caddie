package main

import (
	"github.com/lamurian/caddie/internal/briefing"
	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

// cmdBrief writes briefings/<slug>.md and prints the verdict.
func cmdBrief(args []string, e env) error {
	fs := newFlags("brief", e)
	fs.Bool("json", true, "print JSON (always on)")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usageErr("want `brief <slug>`")
	}
	if err := checkSlug(pos[0]); err != nil {
		return err
	}
	_, layout, prefs, err := loadWorkspace(e)
	if err != nil {
		return err
	}
	posting, err := readPosting(layout, pos[0])
	if err != nil {
		return err
	}
	portals, err := source.LoadAllPortals(layout.Dir(workspace.DirPortals))
	if err != nil {
		return err
	}
	o := briefing.Options{Layout: layout, Slug: pos[0], Today: e.today(),
		Preferences: prefs, Portals: portals}
	// A company name with no letters or digits has no findings file.
	if workspace.Slug(posting.Company) != "" {
		employer, err := findEmployer(posting.Company, e)
		if err != nil {
			return err
		}
		o.Company, o.Research = employer.slug, employer.research
	}
	res, err := briefing.Run(o)
	if err != nil {
		return err
	}
	return writeJSON(e.stdout, res)
}
