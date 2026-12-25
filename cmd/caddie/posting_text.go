package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/lamurian/caddie/internal/posting"
)

// saveText is `posting save --text`.
func saveText(file string, in posting.Text, pos []string, force bool, e env) error {
	if len(pos) != 0 {
		return usageErr("give a URL or --text, not both; say where the text is from with --url")
	}
	if in.URL != "" && !isWebURL(in.URL) {
		return usageErr("--url %q is not an http(s) URL", in.URL)
	}
	var err error
	if in.Text, err = pastedText(file, e); err != nil {
		return err
	}
	o, err := postingOptions(e)
	if err != nil {
		return err
	}
	o.Force = force
	res, err := posting.SaveText(in, o)
	if err != nil {
		return err
	}
	return writeJSON(e.stdout, res)
}

// postingAddPage adds one page to a saved posting's `## Linked pages`.
func postingAddPage(args []string, e env) error {
	fs := newFlags("posting add-page", e)
	fs.Bool("json", true, "print JSON (always on)")
	text := fs.String("text", "", "add pasted text from this file, or - for stdin")
	from := fs.String("url", "", "with --text: where the text was copied from")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	in, err := pageInput(pos, *text, *from)
	if err != nil {
		return err
	}
	if in.Pasted {
		if in.Text, err = pastedText(*text, e); err != nil {
			return err
		}
	}
	o, err := postingOptions(e)
	if err != nil {
		return err
	}
	res, err := posting.AddPage(context.Background(), pos[0], in, o)
	if err != nil {
		return err
	}
	res.Path = wsPath(o.Layout, res.Path)
	return writeJSON(e.stdout, res)
}

// pageInput checks that exactly one of a URL and --text names the page.
func pageInput(pos []string, text, from string) (posting.PageInput, error) {
	var in posting.PageInput
	switch {
	case text != "" && len(pos) == 1:
		in = posting.PageInput{URL: from, Pasted: true}
	case text == "" && from == "" && len(pos) == 2:
		in = posting.PageInput{URL: pos[1]}
	default:
		return in, usageErr("want `posting add-page <slug> <url>` or `posting add-page <slug> --text <file|-> [--url <url>]`")
	}
	if err := checkSlug(pos[0]); err != nil {
		return in, err
	}
	if in.URL != "" && !isWebURL(in.URL) || !in.Pasted && in.URL == "" {
		return in, usageErr("%q is not an http(s) URL", in.URL)
	}
	// A URL ends up in a heading line, so it must not hold spaces.
	if strings.ContainsAny(in.URL, " \t\r\n") {
		return in, usageErr("%q holds spaces", in.URL)
	}
	return in, nil
}

// pastedText reads the file, or stdin for "-", up to one byte more than
// posting accepts, so that it can refuse a longer text.
func pastedText(file string, e env) (string, error) {
	r := e.stdin
	if file != "-" {
		f, err := os.Open(file)
		if errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("%w: no file %s", errNotFound, file)
		}
		if err != nil {
			return "", err
		}
		defer func() { _ = f.Close() }()
		r = f
	}
	if r == nil {
		return "", usageErr("there is no standard input to read")
	}
	data, err := io.ReadAll(io.LimitReader(r, posting.MaxText+1))
	return string(data), err
}
