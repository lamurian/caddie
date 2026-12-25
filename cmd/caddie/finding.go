package main

import (
	"context"
	"path"
	"time"

	"github.com/lamurian/caddie/internal/finding"
	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

const findingUsage = "want `finding add <company> --kind k --source <url> --date d --quote \"…\" \"<fact>\"` " +
	"or `finding show <company>`"

func cmdFinding(args []string, e env) error {
	if len(args) == 0 {
		return usageErr(findingUsage)
	}
	switch args[0] {
	case "add":
		return findingAdd(args[1:], e)
	case "show":
		return findingShow(args[1:], e)
	}
	return usageErr("unknown subcommand %q: %s", args[0], findingUsage)
}

// employer is a company as findings and portals know it.
type employer struct {
	name, slug string
	research   []string
	noFetch    []string // domains whose terms forbid automated collection
	layout     workspace.Layout
	today      time.Time
}

func (m employer) dir() string  { return m.layout.Dir(workspace.DirFindings) }
func (m employer) file() string { return path.Join(workspace.DirFindings, m.slug+".md") }

// findEmployer resolves a company name, slug or portal org. A portal org or
// name means that portal's name, so every spelling shares one file.
func findEmployer(company string, e env) (employer, error) {
	m := employer{name: company, slug: workspace.Slug(company), research: []string{}}
	if m.slug == "" {
		return m, usageErr("%q: the company name has no letters or digits", company)
	}
	_, layout, err := loadLayout(e)
	if err != nil {
		return m, err
	}
	m.layout = layout
	if m.today, err = time.Parse(time.DateOnly, e.today()); err != nil {
		return m, err
	}
	portals, err := source.LoadAllPortals(layout.Dir(workspace.DirPortals))
	if err != nil {
		return m, err
	}
	m.noFetch = source.NoFetchDomains(portals)
	for _, p := range portals {
		if slug := workspace.Slug(p.Name); m.slug == p.Org || m.slug == slug {
			m.name, m.slug = p.Name, slug
			m.research = append(m.research, p.Research...)
			break
		}
	}
	return m, nil
}

type findingAddOutput struct {
	finding.Added
	Path string `json:"path"`
}

func findingAdd(args []string, e env) error {
	fs := newFlags("finding add", e)
	fs.Bool("json", true, "print JSON (always on)")
	var in finding.Entry
	fs.StringVar(&in.Kind, "kind", "", "funding, stability, news, structure or hiring")
	fs.StringVar(&in.Source, "source", "", "the page that states the fact")
	fs.StringVar(&in.Dated, "date", "", "when the fact was published or stated, YYYY-MM-DD")
	fs.StringVar(&in.Quote, "quote", "", "at least five words copied from the page")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 2 {
		return usageErr("want the company and one quoted fact: %s", findingUsage)
	}
	m, err := findEmployer(pos[0], e)
	if err != nil {
		return err
	}
	in.Company, in.Fact = m.name, pos[1]
	store := finding.Store{Dir: m.dir(), Client: e.client, Today: m.today, NoFetch: m.noFetch}
	added, err := store.Add(context.Background(), in)
	if err != nil {
		return err
	}
	return writeJSON(e.stdout, findingAddOutput{Added: added, Path: m.file()})
}

type findingShowOutput struct {
	finding.File
	Path     string         `json:"path"`
	Missing  []finding.Kind `json:"missing_kinds"`
	Research []string       `json:"research"`
}

func findingShow(args []string, e env) error {
	fs := newFlags("finding show", e)
	fs.Bool("json", true, "print JSON (always on)")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usageErr("want exactly one company")
	}
	m, err := findEmployer(pos[0], e)
	if err != nil {
		return err
	}
	f, err := finding.Load(finding.Path(m.dir(), m.name), m.today)
	if err != nil {
		return err
	}
	if f.Company == "" {
		f.Company = m.name
	}
	return writeJSON(e.stdout, findingShowOutput{File: f, Path: m.file(),
		Missing: f.Missing(), Research: m.research})
}
