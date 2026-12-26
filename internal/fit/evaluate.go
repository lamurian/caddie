package fit

// steps are the share of `must` requirements, in percent, that each band
// needs (ADR 0035), strongest first.
var steps = []struct {
	band    Band
	percent int
}{{Strong, 85}, {Competitive, 65}, {Stretch, 40}}

// lower is one band below each band; unlikely is the floor.
var lower = map[Band]Band{Strong: Competitive, Competitive: Stretch,
	Stretch: Unlikely, Unlikely: Unlikely}

// Evaluate checks every `met` and `partial` claim against the corpus and
// computes the bands. t must come from Parse; it is not changed. slug and
// at (YYYY-MM-DD) label the result.
func Evaluate(slug, at string, t Table, c *Corpus) Result {
	r := Result{Slug: slug, At: at, AcceptanceConfidence: ConfidenceLow,
		Requirements: []Requirement{}, Needs: []Need{}, Blockers: []string{}, Unknowns: []string{}}
	for _, req := range t.Requirements {
		r.addRequirement(c.verify(*req))
	}
	for _, n := range t.Needs {
		r.addNeed(*n)
	}
	r.Must.cover()
	r.Desirable.cover()
	r.NextRound = band(r.Must)
	if len(r.Blockers) > 0 {
		r.NextRound = Unlikely
	}
	r.Acceptance = lower[r.NextRound]
	return r
}

// verify turns a claim whose evidence does not count into `missing`.
func (c *Corpus) verify(r Requirement) Requirement {
	if r.Status != StatusMet && r.Status != StatusPartial {
		return r
	}
	r.Origin, r.Reason = c.find(r.Evidence)
	if r.Origin == "" {
		r.Status, r.Downgraded = StatusMissing, true
	}
	return r
}

func (r *Result) addRequirement(req Requirement) {
	r.Requirements = append(r.Requirements, req)
	if req.Level == LevelMust {
		r.Must.add(req.Status)
	} else {
		r.Desirable.add(req.Status)
	}
	if req.Dealbreaker {
		r.gate(req.Status, req.Text)
	}
}

func (r *Result) addNeed(n Need) {
	r.Needs = append(r.Needs, n)
	if n.Importance == ImportanceRequired {
		r.gate(n.Status, n.Need)
	}
}

// gate records a dealbreaker or required need that is missing or unknown.
func (r *Result) gate(status, what string) {
	switch status {
	case StatusMissing:
		r.Blockers = append(r.Blockers, what)
	case StatusUnknown:
		r.Unknowns = append(r.Unknowns, what)
	}
}

func (c *Counts) add(status string) {
	c.Total++
	switch status {
	case StatusMet:
		c.Met++
	case StatusPartial:
		c.Partial++
	case StatusMissing:
		c.Missing++
	case StatusUnknown:
		c.Unknown++
	}
}

// halves scores the requirements in half points: met 2, partial 1.
func (c Counts) halves() int { return 2*c.Met + c.Partial }

func (c *Counts) cover() {
	if c.Total > 0 {
		c.CoveragePercent = 100 * c.halves() / (2 * c.Total)
	}
}

// band compares in integers, so a share exactly on a threshold reaches it.
func band(must Counts) Band {
	for _, s := range steps {
		if must.Total > 0 && 100*must.halves() >= s.percent*2*must.Total {
			return s.band
		}
	}
	return Unlikely
}
