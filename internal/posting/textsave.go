package posting

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/lamurian/caddie/internal/availability"
	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

// Text is a posting the user pasted, with what they know about it. Nothing
// is requested over the network.
type Text struct {
	Text, URL string
	// Title and Company are stated by the caller, for text that lacks them.
	Title, Company string
}

// SaveText builds postings/<slug>.md from pasted text, as Save does from a
// page. Pasted text can close a job but never shows it is open. The same
// URL, or without one the same title, company and text, is saved once.
func SaveText(in Text, o Options) (Result, error) {
	text, err := cleanText(in.Text)
	if err != nil {
		return Result{}, err
	}
	_, portalID, _ := source.PortalFor(o.Portals, in.URL)
	if res, p, ok := findByURL(o.Layout, in.URL); in.URL != "" && ok {
		return o.again(res, p, firstSet(portalID, source.ID(in.URL)), in.URL)
	}
	job, err := o.pastedJob(in, text)
	if err != nil {
		return Result{}, err
	}
	secs := Extract(textHTML(text), job.Title)
	if res, p, ok := o.findPasted(job, secs); in.URL == "" && ok {
		return o.again(res, p, job.ID, "")
	}
	avail := availability.Assess(availability.Input{Job: job, Pasted: true, Today: o.Today,
		Page: &availability.Page{URL: in.URL, Detail: source.Detail{Text: text}}})
	if avail.Status == availability.Closed && !o.Force {
		return Result{}, fmt.Errorf("%w: %s (--force saves it anyway)", ErrClosed, avail.Evidence)
	}
	// A grade in the title is read before the "Grade:" line.
	job.Grade = firstSet(source.TitleGrade(job.Title), job.Grade)
	d := draft{job: job, url: in.URL, avail: avail, secs: secs}
	if portal, _, ok := source.PortalFor(o.Portals, in.URL); ok {
		d.ats = portal.ATS
		d.job.Location = portal.Expand(job.Location, text)
	}
	return o.create(d)
}

// pastedJob completes what the text states with what is known about its URL;
// the title and company the caller states win.
func (o Options) pastedJob(in Text, text string) (source.Job, error) {
	j := parseText(text)
	j.URL = in.URL
	sum := sha256.Sum256([]byte(strings.Join(strings.Fields(text), " ")))
	j.ID = "text:" + hex.EncodeToString(sum[:])[:12]
	if in.URL != "" {
		j.ID = source.ID(in.URL)
		if portal, id, ok := source.PortalFor(o.Portals, in.URL); ok {
			fromPortal(&j, portal, id)
		}
		var err error
		if j, err = o.merge(j, in.URL); err != nil {
			return j, err
		}
	}
	j.Title = strings.Join(strings.Fields(firstSet(in.Title, j.Title)), " ")
	j.Company = strings.Join(strings.Fields(firstSet(in.Company, j.Company)), " ")
	var missing []string
	if j.Title == "" {
		missing = append(missing, "--title")
	}
	if j.Company == "" {
		missing = append(missing, "--company")
	}
	if len(missing) > 0 {
		return j, fmt.Errorf("%w: it does not say who or what the job is: add %s",
			ErrInput, strings.Join(missing, " and "))
	}
	return j, nil
}

// findPasted looks for a posting without URL holding the same job and text.
func (o Options) findPasted(j source.Job, secs Sections) (Result, workspace.Posting, bool) {
	for _, dir := range postingDirs {
		paths, _ := filepath.Glob(filepath.Join(o.Layout.Dir(dir), "*.md"))
		for _, path := range paths {
			data, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			p, body, err := workspace.ParsePosting(path, data)
			if err == nil && p.URL == "" && p.Title == j.Title && p.Company == j.Company &&
				bytes.Contains(body, []byte(secs.Markdown())) {
				return Result{Slug: p.Slug, Path: path, Missing: []string{}, NotStated: []string{},
					Linked: []LinkedPage{}}, p, true
			}
		}
	}
	return Result{}, workspace.Posting{}, false
}
