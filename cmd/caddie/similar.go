package main

import (
	"context"

	"github.com/lamurian/caddie/internal/memory"
	"github.com/lamurian/caddie/internal/similar"
	"github.com/lamurian/caddie/internal/source"
)

// defaultLimit is how many openings `caddie similar` prints unless told
// otherwise: as many as one run can check.
const defaultLimit = similar.MaxPages

func cmdSimilar(args []string, e env) error {
	fs := newFlags("similar", e)
	fs.Bool("json", true, "print JSON (always on for similar)")
	limit := fs.Int("limit", defaultLimit, "print at most n openings (0 = no limit)")
	includeSeen := fs.Bool("include-seen", false, "also show jobs already in .caddie/seen.jsonl")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usageErr("want `similar <slug>`")
	}
	if err := checkSlug(pos[0]); err != nil {
		return err
	}
	if *limit < 0 {
		return usageErr("--limit must be 0 or more")
	}
	cfg, layout, prefs, err := loadWorkspace(e)
	if err != nil {
		return err
	}
	store := memory.Store{Dir: layout.State}
	log, err := store.Log()
	if err != nil {
		return err
	}
	o := similar.Options{Layout: layout, Prefs: prefs, Client: e.client, Today: e.today(), Limit: *limit,
		Keys: source.Keys{AdzunaAppID: cfg.AdzunaAppID, AdzunaAppKey: cfg.AdzunaAppKey}}
	if !*includeSeen {
		o.Seen = log.IDs()
	}
	res, err := similar.Run(context.Background(), pos[0], o)
	if err != nil {
		return err
	}
	for _, p := range log.Problems {
		res.Notices = append(res.Notices, p.String())
	}
	// So that `seen add` and `posting save` know these jobs.
	if err := store.Remember(res.Jobs()); err != nil {
		return err
	}
	for _, m := range res.Results {
		m.Summary = "" // the page is one link away; keep the output short
	}
	return writeJSON(e.stdout, res)
}
