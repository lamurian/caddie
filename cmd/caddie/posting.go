package main

import (
	"context"
	"net/url"

	"github.com/lamurian/caddie/internal/memory"
	"github.com/lamurian/caddie/internal/posting"
	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

const postingUsage = "want `posting save <url>`, `posting check <slug>` or " +
	"`posting steps <slug> \"<step>\"…`"

func cmdPosting(args []string, e env) error {
	if len(args) == 0 {
		return usageErr(postingUsage)
	}
	switch args[0] {
	case "save":
		return postingSave(args[1:], e)
	case "check":
		return postingCheck(args[1:], e)
	case "steps":
		return postingSteps(args[1:], e)
	}
	return usageErr(postingUsage)
}

func postingSave(args []string, e env) error {
	fs := newFlags("posting save", e)
	fs.Bool("json", true, "print JSON (always on)")
	force := fs.Bool("force", false, "save even when the posting is closed")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usageErr("want exactly one URL")
	}
	if u, err := url.Parse(pos[0]); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return usageErr("%q is not an http(s) URL", pos[0])
	}
	o, err := postingOptions(e)
	if err != nil {
		return err
	}
	o.Force = *force
	res, err := posting.Save(context.Background(), pos[0], o)
	if err != nil {
		return err
	}
	return writeJSON(e.stdout, res)
}

// postingCheck re-reads a saved posting's availability.
func postingCheck(args []string, e env) error {
	fs := newFlags("posting check", e)
	fs.Bool("json", true, "print JSON (always on)")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usageErr("want `posting check <slug>`")
	}
	if err := checkSlug(pos[0]); err != nil {
		return err
	}
	o, err := postingOptions(e)
	if err != nil {
		return err
	}
	res, err := posting.Check(context.Background(), pos[0], o)
	if err != nil {
		return err
	}
	res.Path = wsPath(o.Layout, res.Path)
	return writeJSON(e.stdout, res)
}

// postingOptions is the workspace and every portal config, for posting
// commands that fetch.
func postingOptions(e env) (posting.Options, error) {
	_, layout, err := loadLayout(e)
	if err != nil {
		return posting.Options{}, err
	}
	portals, err := source.LoadAllPortals(layout.Dir(workspace.DirPortals))
	if err != nil {
		return posting.Options{}, err
	}
	return posting.Options{
		Layout: layout, Store: memory.Store{Dir: layout.State}, Client: e.client, Today: e.today(),
		Portals: portals,
	}, nil
}
