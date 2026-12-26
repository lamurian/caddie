package main

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/lamurian/caddie/internal/document"
	"github.com/lamurian/caddie/internal/memory"
	"github.com/lamurian/caddie/internal/profile"
	"github.com/lamurian/caddie/internal/workspace"
)

// verifyOutput is what `caddie verify --json` prints. Hash is set only on
// a pass; the arrays are never null.
type verifyOutput struct {
	Path        string               `json:"path"`
	OK          bool                 `json:"ok"`
	Claims      int                  `json:"claims"`
	Untraceable []document.Claim     `json:"untraceable"`
	Reworded    []document.Rewording `json:"reworded"`
	Hash        string               `json:"hash,omitempty"`
	Notices     []string             `json:"notices"`
}

func cmdVerify(args []string, e env) error {
	fs := newFlags("verify", e)
	asJSON := fs.Bool("json", false, "print the report as JSON")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usageErr("want `verify <doc.md>`")
	}
	path := filepath.Clean(pos[0])
	d, err := parseDraft(path)
	if err != nil {
		return err
	}
	content, err := readDoc(path)
	if err != nil {
		return err
	}
	_, layout, err := loadLayout(e)
	if err != nil {
		return err
	}
	src, notices, err := verifySources(layout, d)
	if err != nil {
		return err
	}
	r := d.verify(content, src)
	out := verifyOutput{Path: path, OK: r.OK(), Claims: r.Claims,
		Untraceable: r.Untraceable, Reworded: r.Reworded, Notices: notices}
	if out.OK {
		if out.Hash, err = recordVerified(layout, path, content, e.today()); err != nil {
			return err
		}
	}
	if err := printVerify(e.stdout, out, *asJSON); err != nil {
		return err
	}
	return verifyFailure(out)
}

// verifyFailure is the error of a draft that did not pass, else nil.
func verifyFailure(out verifyOutput) error {
	switch {
	case out.OK:
		return nil
	case out.Claims == 0:
		return fmt.Errorf("%w: the draft states no claims: %s", errCheckFailed, out.Path)
	}
	return fmt.Errorf("%w: %d untraceable claim(s) in %s", errCheckFailed, len(out.Untraceable), out.Path)
}

// recordVerified records content as verified under the draft's path
// relative to the workspace root (absolute when outside it).
func recordVerified(layout workspace.Layout, path string, content []byte, today string) (string, error) {
	rec, err := document.RecordPath(layout.Root, path)
	if err != nil {
		return "", err
	}
	return document.RecordVerified(layout.State, rec, content, today)
}

// readDoc reads a draft or posting named on the command line; a missing
// file is exit 5.
func readDoc(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w: no file %q", errNotFound, path)
	}
	return data, err
}

// draft is what a draft's path says about it: the posting slug it belongs
// to and, for an email, its kind.
type draft struct{ slug, email string }

// parseDraft reads resumes/<slug>.md, cover-letters/<slug>.md or, for any
// file directly in an emails/ directory, emails/<slug>-<kind>.md.
func parseDraft(path string) (draft, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return draft{}, err
	}
	if filepath.Base(filepath.Dir(abs)) != workspace.DirEmails {
		return draft{slug: strings.TrimSuffix(filepath.Base(abs), ".md")}, nil
	}
	slug, kind, err := document.ParseEmailName(filepath.Base(abs))
	return draft{slug: slug, email: kind}, err
}

func (d draft) verify(content []byte, src document.Sources) document.Report {
	if d.email != "" {
		return document.VerifyEmail(content, src)
	}
	return document.Verify(content, src)
}

// verifySources gathers what the draft may claim: the profile, and the
// answers and targets of its posting, and for a negotiation email the
// posting's salary fields. Without a posting only the global answers
// count, and a notice says so.
func verifySources(layout workspace.Layout, d draft) (document.Sources, []string, error) {
	slug := d.slug
	notices := []string{}
	prof, err := profile.Load(layout.History())
	if err != nil {
		return document.Sources{}, nil, err
	}
	a, err := memory.LoadAnswers(layout.Answers)
	if err != nil {
		return document.Sources{}, nil, err
	}
	src := document.Sources{Profile: prof}
	p, err := postingFor(layout, slug)
	switch {
	case errors.Is(err, errNotFound):
		notices = append(notices, fmt.Sprintf("no posting %q: checked against global answers only", slug))
		src.Answers = answerValues(a.For("", ""))
	case err != nil:
		return src, nil, err
	default:
		src.Targets = []string{p.Company, p.Title}
		src.Answers = answerValues(a.For(slug, workspace.Slug(p.Company)))
		if d.email == document.EmailNegotiation {
			src.Pay = document.Pay{Min: p.SalaryMin, Max: p.SalaryMax, Currency: p.SalaryCurrency}
		}
	}
	return src, notices, nil
}

// postingFor is findPosting for a name that may not be a slug at all.
func postingFor(layout workspace.Layout, slug string) (workspace.Posting, error) {
	if checkSlug(slug) != nil {
		return workspace.Posting{}, errNotFound
	}
	return findPosting(layout, slug)
}

func answerValues(list []memory.Answer) []string {
	out := make([]string, 0, len(list))
	for _, a := range list {
		out = append(out, a.Value)
	}
	return out
}

// printVerify prints the report: each untraceable claim as
// "<path>:<line>: <kind>: <text>", a three-line block per reworded bullet,
// then notes, then one summary line.
func printVerify(w io.Writer, out verifyOutput, asJSON bool) error {
	if asJSON {
		return writeJSON(w, out)
	}
	var b strings.Builder
	for _, c := range out.Untraceable {
		fmt.Fprintf(&b, "%s:%d: %s: %s\n", out.Path, c.Line, c.Kind, c.Text)
	}
	for _, r := range out.Reworded {
		fmt.Fprintf(&b, "reworded (not a failure) %s:%d\n  draft:   %s\n  history: %s\n",
			out.Path, r.Line, r.Text, cmp.Or(r.History, "(no bullet in this entry)"))
	}
	for _, n := range out.Notices {
		fmt.Fprintf(&b, "note: %s\n", n)
	}
	b.WriteString(verifySummary(out))
	_, err := io.WriteString(w, b.String())
	return err
}

// verifySummary is the last line of the text report.
func verifySummary(out verifyOutput) string {
	switch {
	case out.OK:
		return fmt.Sprintf("verified %s: %d claims traced, hash %s\n", out.Path, out.Claims, out.Hash)
	case out.Claims == 0:
		return fmt.Sprintf("%s: not verified: the draft states no claims\n", out.Path)
	}
	return fmt.Sprintf("%s: %d of %d claims untraceable\n", out.Path, len(out.Untraceable), out.Claims)
}
