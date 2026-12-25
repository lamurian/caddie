package source

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/andybalholm/cascadia"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// JobAPI is a portal's `job`: how to read one job from the employer's own
// API, for job pages that need JavaScript. {id} in url and body becomes the
// id detail_url captures.
type JobAPI struct {
	URL      string    `yaml:"url"`
	Method   string    `yaml:"method"` // GET (default) or POST
	Body     string    `yaml:"body"`
	JSONPath string    `yaml:"json_path"` // to the job, or a list holding it
	Fields   JobFields `yaml:"fields"`
	// Headings selects the section titles inside the description HTML.
	Headings string `yaml:"headings"`
}

// JobFields are dotted key paths inside the job's JSON object.
type JobFields struct {
	ID          string `yaml:"id"`
	Title       string `yaml:"title"`
	Location    string `yaml:"location"`
	Deadline    string `yaml:"deadline"`
	Grade       string `yaml:"grade"`
	Contract    string `yaml:"contract"`
	Description string `yaml:"description"` // HTML
}

var safeID = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

func (p Portal) checkJob() *problem {
	a := p.Job
	if a == nil {
		return nil
	}
	method := strings.ToUpper(a.Method)
	switch {
	case !absoluteHTTP(a.URL):
		return &problem{"job.url", "must be an absolute http(s) URL"}
	case method != "" && method != "GET" && method != "POST":
		return &problem{"job.method", fmt.Sprintf("%q is not one of GET|POST", a.Method)}
	case a.Body != "" && method != "POST":
		return &problem{"job.body", "only allowed with method: POST"}
	case !strings.Contains(a.URL+a.Body, "{id}"):
		return &problem{"job.url", "url or body must contain {id}"}
	case !strings.Contains(p.DetailURL, "{id}"):
		return &problem{"job", "needs a detail_url with {id}"}
	case a.Fields.ID == "" || a.Fields.Title == "" || a.Fields.Description == "":
		return &problem{"job.fields", "id, title and description are required"}
	}
	if _, err := cascadia.Compile(a.Headings); a.Headings != "" && err != nil {
		return &problem{"job.headings", err.Error()}
	}
	return nil
}

// FetchPosting is Fetch for a page portal knows (nil for none): the job is
// read from the employer's API when the portal names one and it has the job.
// When that request fails, a page that says enough by itself still counts.
func FetchPosting(ctx context.Context, c Doer, portal *Portal, rawURL string) (Detail, error) {
	if portal == nil || portal.Job == nil {
		return Fetch(ctx, c, rawURL)
	}
	d, found, err := portal.readJob(ctx, c, rawURL)
	if found {
		return d, nil
	}
	page, perr := Fetch(ctx, c, rawURL)
	if err != nil && (perr != nil || page.Scripted && page.Unreadable()) {
		return Detail{}, err
	}
	return page, perr
}

// minScriptedWords is the least a page that runs scripts must say to count
// as a posting: an empty JavaScript shell says less.
const minScriptedWords = 25

// Unreadable reports a page that gave no posting text to speak of.
func (d Detail) Unreadable() bool {
	n := len(strings.Fields(Text(d.HTML)))
	return n == 0 || d.Scripted && n < minScriptedWords
}

func (p Portal) readJob(ctx context.Context, c Doer, rawURL string) (Detail, bool, error) {
	id, ok := p.Matches(rawURL)
	if !ok || !safeID.MatchString(id) {
		return Detail{}, false, nil
	}
	a := p.Job
	fill := func(s string) string { return strings.ReplaceAll(s, "{id}", id) }
	method := firstNonEmpty(strings.ToUpper(a.Method), "GET")
	data, err := send(ctx, c, method, fill(a.URL), "application/json", fill(a.Body), p.Headers)
	if err != nil {
		return Detail{}, false, err
	}
	obj, err := a.find(data, id)
	if err != nil {
		return Detail{}, false, fmt.Errorf("%w: %s: job.json_path %q: %v", ErrFetch, p.SourceName(), a.JSONPath, err)
	}
	if obj == nil {
		return Detail{}, false, nil
	}
	return p.jobDetail(obj, rawURL), true, nil
}

// find returns the object at json_path whose id is id, or nil.
func (a JobAPI) find(data []byte, id string) (map[string]any, error) {
	var doc any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	node, err := jsonLookup(doc, a.JSONPath)
	if err != nil {
		return nil, err
	}
	list, ok := node.([]any)
	if !ok {
		list = []any{node}
	}
	for _, el := range list {
		obj, ok := el.(map[string]any)
		if v, err := jsonLookup(obj, a.Fields.ID); ok && err == nil && jsonText(v) == id {
			return obj, nil
		}
	}
	return nil, nil
}

func (p Portal) jobDetail(obj map[string]any, rawURL string) Detail {
	f := p.Job.Fields
	read := func(path string) string {
		if path == "" {
			return ""
		}
		v, err := jsonLookup(obj, path)
		if err != nil {
			return ""
		}
		return jsonText(v)
	}
	// The description keeps its line breaks, which jsonText collapses.
	raw, _ := jsonLookup(obj, f.Description)
	desc, _ := raw.(string)
	desc = markHeadings(desc, p.Job.Headings)
	j := Job{ID: ID(rawURL), Source: p.SourceName(), URL: rawURL, Company: p.Name,
		Title: jobTitle(read(f.Title)), Location: read(f.Location), Contract: read(f.Contract),
		Grade: LabelGrade(read(f.Grade)), Deadline: p.deadline(read(f.Deadline)), Summary: summarise(Text(desc))}
	j.WorkMode = WorkMode(j.Location)
	return Detail{Job: j, HTML: desc, Links: descriptionLinks(desc, rawURL), Listed: true}
}

// markHeadings turns the elements sel matches into headings.
func markHeadings(doc, sel string) string {
	matcher, err := cascadia.Compile(sel)
	root, perr := html.Parse(strings.NewReader(doc))
	if sel == "" || err != nil || perr != nil {
		return doc
	}
	for _, n := range matcher.MatchAll(root) {
		n.DataAtom, n.Data = atom.H3, "h3"
	}
	return renderNode(root)
}
