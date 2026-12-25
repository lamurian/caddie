package harness

import (
	"fmt"
	"slices"
	"strings"
)

// run is one compared workspace.
type run struct {
	label, path string
	info        Info
	command     []string
	outcomes    map[string]*outcomeOfRun
}

// of is the outcome of a scenario; one never started is not run.
func (r run) of(id string) *outcomeOfRun {
	if o := r.outcomes[id]; o != nil {
		return o
	}
	return &outcomeOfRun{NotRun: "not run"}
}

// Compare reads finished fixture workspaces and returns a Markdown report
// with a table per scenario. pass is true only when every scenario ran in
// every workspace, met what is expected and was the same in all of them.
func Compare(scenarios []Scenario, workspaces []string) (report string, pass bool, err error) {
	if len(workspaces) == 0 || len(workspaces) > 26 {
		return "", false, fmt.Errorf("give 1 to 26 workspaces, not %d", len(workspaces))
	}
	var runs []run
	for i, ws := range workspaces {
		r, err := readRun(string(rune('A'+i)), ws)
		if err != nil {
			return "", false, err
		}
		runs = append(runs, r)
	}
	tables := make([]table, len(scenarios))
	for i, s := range scenarios {
		tables[i] = compareScenario(s, runs)
	}
	pass = !slices.ContainsFunc(tables, func(t table) bool { return !t.passed() })
	return render(runs, tables), pass, nil
}

func readRun(label, path string) (run, error) {
	ws, info, err := open(path)
	if err != nil {
		return run{}, err
	}
	events, err := readEvents(ws)
	if err != nil {
		return run{}, err
	}
	r := run{label: label, path: ws, info: info, outcomes: outcomes(events)}
	for _, e := range events {
		if e.Type == eventStart {
			r.command = e.Command
		}
	}
	return r, nil
}

// The words of the report.
const (
	cellFail   = "FAIL"
	cellPass   = "pass"
	cellSame   = "same"
	cellDiffer = "DIFFER"
	cellNone   = "-" // nothing to compare with
	cellNotRun = "not run"
)

// row is one check across the runs.
type row struct {
	name  string
	cells []string
}

// between compares the cells of the runs that ran the scenario.
func (r row) between() string {
	ran := slices.DeleteFunc(slices.Clone(r.cells), func(c string) bool { return c == cellNotRun })
	switch {
	case len(ran) < 2:
		return cellNone
	case len(slices.Compact(slices.Sorted(slices.Values(ran)))) > 1:
		return cellDiffer
	}
	return cellSame
}

type table struct {
	id     string
	status []string // per run: pass, FAIL or why it did not run
	rows   []row
	notes  []string
}

func (t table) between() string {
	out := cellNone
	for _, r := range t.rows {
		switch r.between() {
		case cellDiffer:
			return cellDiffer
		case cellSame:
			out = cellSame
		}
	}
	return out
}

func (t table) passed() bool {
	return t.between() != cellDiffer &&
		!slices.ContainsFunc(t.status, func(s string) bool { return s != cellPass })
}

func (t table) ran() bool {
	return slices.ContainsFunc(t.status, func(s string) bool { return !strings.HasPrefix(s, "not run") })
}

func compareScenario(s Scenario, runs []run) table {
	t := table{id: s.ID}
	outs := make([]*outcomeOfRun, len(runs))
	for i, r := range runs {
		outs[i] = r.of(s.ID)
		t.status = append(t.status, cellPass)
		if outs[i].NotRun != "" {
			t.status[i] = outs[i].NotRun
		}
		t.notes = append(t.notes, notes(s, r.label, outs[i])...)
	}
	for _, c := range checks {
		row, ok := c.row(s, outs)
		if !ok {
			continue
		}
		for i := range row.cells {
			if t.status[i] == cellPass && strings.HasPrefix(row.cells[i], cellFail) {
				t.status[i] = cellFail
			}
		}
		t.rows = append(t.rows, row)
	}
	t.notes = append(t.notes, statusDiffs(runs, outs)...)
	return t
}

// row fills one check; ok is false when neither the scenario nor any run
// has anything to say.
func (c check) row(s Scenario, outs []*outcomeOfRun) (row, bool) {
	want := c.want(s)
	out := row{name: c.name}
	if want != "" {
		out.name += " (want " + want + ")"
	}
	// Drafts are only worth a row when there are drafts, or must be.
	said := want != "" && (c.name != "drafts" || len(s.Drafts) > 0)
	for _, o := range outs {
		if o.NotRun != "" {
			out.cells = append(out.cells, cellNotRun)
			continue
		}
		value := c.value(s, o)
		cell := value
		if want != "" && c.pass(s, o) {
			cell = strings.TrimSuffix(cellPass+": "+value, ": ")
		} else if want != "" {
			cell = strings.TrimSuffix(cellFail+": "+value, ": ")
			said = true
		}
		said = said || value != "" && value != none
		out.cells = append(out.cells, cell)
	}
	return out, said
}

// notes explain what a cell cannot: which command was missing or forbidden,
// which file or draft is concerned.
func notes(s Scenario, label string, o *outcomeOfRun) []string {
	if o.NotRun != "" {
		return nil
	}
	var out []string
	add := func(what string, list []string) {
		if len(list) > 0 {
			out = append(out, fmt.Sprintf("%s %s: %s", label, what, strings.Join(list, ", ")))
		}
	}
	add("did not run", missing(s, o))
	add("forbidden", forbidden(s, o))
	var bad []string
	for _, d := range o.Drafts {
		if d.State != draftVerified {
			bad = append(bad, d.Path+" "+d.State)
		}
	}
	add("drafts", bad)
	if len(o.Calls) == 0 {
		out = append(out, label+" logged no caddie call: check that bin/caddie was first in PATH")
	}
	if o.Times > 1 {
		out = append(out, fmt.Sprintf("%s ran this prompt %d times; only the last counts", label, o.Times))
	}
	return out
}
