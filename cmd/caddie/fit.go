package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/lamurian/caddie/internal/fit"
	"github.com/lamurian/caddie/internal/memory"
	"github.com/lamurian/caddie/internal/workspace"
)

// cmdFit checks a requirement table against history/, computes the bands,
// saves the result and prints it.
func cmdFit(args []string, e env) error {
	fs := newFlags("fit", e)
	fs.Bool("json", true, "print JSON (always on)")
	file := fs.String("table", "", "requirement table (YAML); - reads stdin")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 || *file == "" {
		return usageErr("want `fit <slug> --table <file|->`")
	}
	slug := pos[0]
	if err := checkSlug(slug); err != nil {
		return err
	}
	_, layout, err := loadLayout(e)
	if err != nil {
		return err
	}
	if err := savedPosting(layout, slug); err != nil {
		return err
	}
	table, err := readTable(*file, e.stdin)
	if err != nil {
		return err
	}
	corpus, err := fitCorpus(layout)
	if err != nil {
		return err
	}
	r := fit.Evaluate(slug, e.today(), table, corpus)
	if err := fit.Save(layout.State, r); err != nil {
		return err
	}
	return writeJSON(e.stdout, r)
}

// savedPosting checks that postings/<slug>.md exists and is a posting.
func savedPosting(layout workspace.Layout, slug string) error {
	path := filepath.Join(layout.Dir(workspace.DirPostings), slug+".md")
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w: no posting %q in postings/", errNotFound, slug)
	}
	if err != nil {
		return err
	}
	_, _, err = workspace.ParsePosting(path, data)
	return err
}

func readTable(file string, stdin io.Reader) (fit.Table, error) {
	var data []byte
	var err error
	if file == "-" {
		file = "stdin"
		data, err = io.ReadAll(stdin)
	} else {
		data, err = readDoc(file)
	}
	if err != nil {
		return fit.Table{}, err
	}
	return fit.Parse(file, data)
}

// fitCorpus is history/ plus the global answers.
func fitCorpus(layout workspace.Layout) (*fit.Corpus, error) {
	a, err := memory.LoadAnswers(layout.Answers)
	if err != nil {
		return nil, err
	}
	return fit.NewCorpus(layout.History(), answerValues(a.For("", "")))
}
