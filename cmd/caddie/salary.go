package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/lamurian/caddie/internal/salary"
	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

// cmdSalary asks every pay source about a saved posting, saves the report and
// prints it.
func cmdSalary(args []string, e env) error {
	fs := newFlags("salary", e)
	fs.Bool("json", true, "print JSON (always on)")
	country := fs.String("country", "", "two-letter code, when the location does not tell it")
	isco := fs.String("isco", "", "ISCO-08 code of the occupation, when the title does not tell it")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usageErr("want `salary <slug> [--country cc] [--isco code]`")
	}
	if err := checkSlug(pos[0]); err != nil {
		return err
	}
	cfg, layout, err := loadLayout(e)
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
	report, err := salary.Build(context.Background(), salary.Input{
		Posting: posting, Today: e.today(), ScaleDir: filepath.Join(layout.State, salary.FetchedDir),
		RecipeDir: layout.Dir(salary.RecipeDir), Portals: portals,
		Client: e.client, AdzunaID: cfg.AdzunaAppID, AdzunaKey: cfg.AdzunaAppKey,
		Country: *country, ISCO: *isco,
	})
	if err != nil {
		return err
	}
	if err := salary.Save(layout.State, report); err != nil {
		return err
	}
	return writeJSON(e.stdout, report)
}

// readPosting reads postings/<slug>.md. The file name is the slug.
func readPosting(layout workspace.Layout, slug string) (workspace.Posting, error) {
	path := filepath.Join(layout.Dir(workspace.DirPostings), slug+".md")
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return workspace.Posting{}, fmt.Errorf("%w: no posting %q in postings/", errNotFound, slug)
	}
	if err != nil {
		return workspace.Posting{}, err
	}
	p, _, err := workspace.ParsePosting(path, data)
	p.Slug = slug
	return p, err
}
