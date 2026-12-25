package similar

import (
	"net/url"
	"slices"
	"strings"

	"github.com/lamurian/caddie/internal/source"
)

// Match is one similar opening.
type Match struct {
	source.Job
	Grade        string  `json:"grade,omitempty"`
	SameEmployer bool    `json:"same_employer"`
	Score        int     `json:"score"`
	Points       Points  `json:"points"`
	Matched      Matched `json:"matched"`
	Availability string  `json:"availability"`
	Evidence     string  `json:"availability_evidence"`
}

// picker drops the jobs that are not to be shown: excluded by preferences,
// the seed itself, one already picked, unrelated or seen.
type picker struct {
	seed     Seed
	seedID   string
	o        Options
	taken    map[string]bool     // URLs and IDs already looked at
	postings map[string][]*Match // by title and employer
	out      []*Match
	hidden   int
}

func (p *picker) add(f found) {
	j := f.job
	if p.excluded(j) || p.taken[urlKey(j.URL)] || p.taken[j.ID] {
		return
	}
	p.taken[urlKey(j.URL)], p.taken[j.ID] = true, true
	grade := gradeOf(j.Title, j.Grade)
	m := &Match{Job: j, Grade: grade, SameEmployer: f.same}
	if p.isSeed(m) || p.isCopy(m) {
		return
	}
	m.score(p.seed, "")
	if !p.seed.related(j.Title, grade, m.Matched) {
		return
	}
	if p.o.Seen[j.ID] {
		p.hidden++
		return
	}
	p.out = append(p.out, m)
}

// score sets the match's points; text is its page's, when one was read.
func (m *Match) score(s Seed, text string) {
	m.Points, m.Matched = s.score(m.Job, m.Grade, m.Summary+"\n"+text)
	m.Score = m.Points.total()
}

func (p *picker) excluded(j source.Job) bool {
	title := strings.ToLower(j.Title)
	role := func(r string) bool { return r != "" && strings.Contains(title, strings.ToLower(r)) }
	company := func(c string) bool { return strings.EqualFold(strings.TrimSpace(c), strings.TrimSpace(j.Company)) }
	return slices.ContainsFunc(p.o.Prefs.Roles.Exclude, role) ||
		slices.ContainsFunc(p.o.Prefs.Companies.Exclude, company)
}

// isSeed reports the saved posting itself, or the same job listed elsewhere.
// One source giving two IDs means two vacancies, however alike.
func (p *picker) isSeed(m *Match) bool {
	if p.seed.url != "" && urlKey(m.URL) == urlKey(p.seed.url) || p.seedID != "" && m.ID == p.seedID {
		return true
	}
	from := source.SourceOf(m.ID)
	if from != "" && from == source.SourceOf(p.seedID) {
		return false
	}
	return titleKey(m.Title, m.Grade) == titleKey(p.seed.Title, p.seed.Grade) &&
		(m.SameEmployer || employerKey(m.Company) == employerKey(p.seed.Company)) &&
		samePlaces(m.Location, p.seed.Location)
}

// isCopy reports a job another source already gave, and remembers m if not.
func (p *picker) isCopy(m *Match) bool {
	company := employerKey(m.Company)
	if m.SameEmployer {
		company = ""
	}
	key := titleKey(m.Title, m.Grade) + "\x00" + company
	for _, other := range p.postings[key] {
		if source.SourceOf(other.ID) != source.SourceOf(m.ID) && samePlaces(m.Location, other.Location) {
			return true
		}
	}
	p.postings[key] = append(p.postings[key], m)
	return false
}

// samePlaces reports locations that may be one: a shared word, or one unknown.
func samePlaces(a, b string) bool {
	x, y := placeWords(a), placeWords(b)
	return len(x) == 0 || len(y) == 0 || share(x, y)
}

// urlKey ignores what does not change the page a URL names.
func urlKey(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	return strings.ToLower(u.Host) + strings.TrimSuffix(u.Path, "/") + "?" + u.RawQuery
}
