package main

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/lamurian/caddie/internal/document"
	"github.com/lamurian/caddie/internal/memory"
	"github.com/lamurian/caddie/internal/outcome"
	"github.com/lamurian/caddie/internal/profile"
	"github.com/lamurian/caddie/internal/workspace"
)

const outcomeUsage = "want `outcome add <slug> <stage> [--on <date>] [--note \"…\"]`, " +
	"`outcome list [<slug>]` or `outcome stats`"

// cmdOutcome logs and reports what happened to applications (ADR 0035).
// The rules and the archive live in internal/outcome; this is wiring only.
func cmdOutcome(args []string, e env) error {
	if len(args) == 0 {
		return usageErr(outcomeUsage)
	}
	switch args[0] {
	case "add":
		return outcomeAdd(args[1:], e)
	case "list":
		return outcomeList(args[1:], e)
	case "stats":
		return outcomeStats(args[1:], e)
	}
	return usageErr(outcomeUsage)
}

func outcomeAdd(args []string, e env) error {
	fs := newFlags("outcome add", e)
	fs.Bool("json", true, "print JSON (always on)")
	on := fs.String("on", "", "date it happened, YYYY-MM-DD (default today)")
	note := fs.String("note", "", "one line to remember")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 2 {
		return usageErr(outcomeUsage)
	}
	if err := checkSlug(pos[0]); err != nil {
		return err
	}
	_, layout, prefs, err := loadWorkspace(e)
	if err != nil {
		return err
	}
	req := outcome.Request{Slug: pos[0], Stage: outcome.Stage(pos[1]), On: *on, Note: *note,
		Today: e.today(), FollowUpDays: prefs.Apply.FollowUpDays}
	if req.Stage == outcome.Applied {
		if req.ResumePDF, req.LetterPDF, err = pdfNames(layout, req.Slug); err != nil {
			return err
		}
	}
	res, err := outcome.Add(layout, req)
	if err != nil {
		return err
	}
	return writeJSON(e.stdout, res)
}

// pdfNames names the PDFs to archive from history/'s identity and the
// posting's title and company. A posting not in postings/ is not archived,
// so it needs none; outcome.Add reports one that is nowhere.
func pdfNames(layout workspace.Layout, slug string) (resume, letter string, err error) {
	path := filepath.Join(layout.Dir(workspace.DirPostings), slug+".md")
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	p, _, err := workspace.ParsePosting(path, data)
	if err != nil {
		return "", "", err
	}
	prof, err := profile.Load(layout.History())
	if err != nil {
		return "", "", err
	}
	name := prof.Identity.Name
	return document.PDFName(name, document.KindResume, p.Title, p.Company),
		document.PDFName(name, document.KindCoverLetter, p.Title, p.Company), nil
}

// outcomeListOutput is what `caddie outcome list` prints.
type outcomeListOutput struct {
	Outcomes []outcome.Entry  `json:"outcomes"`
	Problems []memory.Problem `json:"problems"`
}

func outcomeList(args []string, e env) error {
	fs := newFlags("outcome list", e)
	fs.Bool("json", true, "print JSON (always on)")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) > 1 {
		return usageErr(outcomeUsage)
	}
	if len(pos) == 1 {
		if err := checkSlug(pos[0]); err != nil {
			return err
		}
	}
	_, layout, err := loadLayout(e)
	if err != nil {
		return err
	}
	log, err := outcome.ReadLog(layout.State)
	if err != nil {
		return err
	}
	out := outcomeListOutput{Outcomes: log.Entries, Problems: log.Problems}
	if len(pos) == 1 {
		out.Outcomes = log.For(pos[0])
		if len(out.Outcomes) == 0 {
			// Nothing logged is fine for a posting; an unknown slug is not.
			if _, err := findPosting(layout, pos[0]); err != nil {
				return err
			}
		}
	}
	return writeJSON(e.stdout, out)
}

func outcomeStats(args []string, e env) error {
	fs := newFlags("outcome stats", e)
	fs.Bool("json", true, "print JSON (always on)")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	_, layout, err := loadLayout(e)
	if err != nil {
		return err
	}
	log, err := outcome.ReadLog(layout.State)
	if err != nil {
		return err
	}
	return writeJSON(e.stdout, log.Stats())
}
