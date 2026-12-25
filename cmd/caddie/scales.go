package main

import (
	"context"
	"path/filepath"
	"time"

	"github.com/lamurian/caddie/internal/posting"
	"github.com/lamurian/caddie/internal/salary"
	"github.com/lamurian/caddie/internal/scales"
)

const scalesUsage = "want `scales fetch [<scale>…]` or `scales list`"

// cmdScales downloads the official pay scales, or says which are downloaded.
func cmdScales(args []string, e env) error {
	if len(args) > 0 {
		switch args[0] {
		case "fetch":
			return scalesFetch(args[1:], e)
		case "list":
			return scalesList(args[1:], e)
		}
	}
	return usageErr(scalesUsage)
}

func scalesFetch(args []string, e env) error {
	fs := newFlags("scales fetch", e)
	fs.Bool("json", true, "print JSON (always on)")
	ids, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	set, err := scaleSet(e)
	if err != nil {
		return err
	}
	f := scales.Fetcher{Set: set, Client: e.client}
	if bin, err := e.lookPath("pdftotext"); err == nil {
		f.PDF = posting.PDFToTextUpTo(bin, scales.PDFPages)
	}
	results, fetchErr := f.Fetch(context.Background(), ids)
	if results != nil {
		if err := writeJSON(e.stdout, map[string]any{"scales": results}); err != nil {
			return err
		}
	}
	return fetchErr
}

func scalesList(args []string, e env) error {
	fs := newFlags("scales list", e)
	fs.Bool("json", true, "print JSON (always on)")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	set, err := scaleSet(e)
	if err != nil {
		return err
	}
	entries, err := set.List()
	if err != nil {
		return err
	}
	return writeJSON(e.stdout, map[string]any{"scales": entries})
}

func scaleSet(e env) (scales.Set, error) {
	_, layout, err := loadLayout(e)
	if err != nil {
		return scales.Set{}, err
	}
	today, err := time.Parse(time.DateOnly, e.today())
	return scales.Set{Recipes: layout.Dir(salary.RecipeDir),
		Dir: filepath.Join(layout.State, salary.FetchedDir), Today: today}, err
}
