package harness

import (
	"fmt"
	"slices"
	"strings"
)

// outcomeOfRun is what one prompt of one workspace left behind.
type outcomeOfRun struct {
	// NotRun says why there is nothing to compare; "" for a finished prompt.
	NotRun  string
	Times   int      // how often the prompt was run; the last one counts
	Calls   []Event  // the caddie calls, in order
	Changed []string // guarded files changed outside caddie
	Drafts  []Draft
}

// outcomes splits a log into the last run of each scenario.
func outcomes(events []Event) map[string]*outcomeOfRun {
	out := map[string]*outcomeOfRun{}
	var open *outcomeOfRun
	for _, e := range events {
		switch e.Type {
		case eventStart:
			times := 1
			if old := out[e.Scenario]; old != nil {
				times = old.Times + 1
			}
			open = &outcomeOfRun{NotRun: "not run: partial, it did not finish", Times: times}
			out[e.Scenario] = open
		case eventCall:
			if open != nil {
				open.Calls = append(open.Calls, e)
			}
		case eventChanged:
			if open != nil {
				open.Changed = append(open.Changed, e.Files...)
			}
		case eventEnd:
			open = end(out[e.Scenario], e)
		}
	}
	return out
}

func end(r *outcomeOfRun, e Event) *outcomeOfRun {
	if r == nil {
		return nil
	}
	r.Drafts, r.NotRun = e.Drafts, ""
	if e.Exit != 0 {
		r.NotRun = fmt.Sprintf("not run: the harness exited %d", e.Exit)
	}
	return nil
}

// grouped are the commands whose first argument is part of their name.
var grouped = []string{"posting", "answers", "outcome", "finding", "seen", "render"}

// commandName is "posting save", "fit", …; a request for help is "help".
func commandName(args []string) string {
	help := func(a string) bool { return a == "help" || a == "-h" || a == "-help" || a == "--help" }
	switch {
	case len(args) == 0 || slices.ContainsFunc(args, help):
		return "help"
	case slices.Contains(grouped, args[0]) && len(args) > 1 && !strings.HasPrefix(args[1], "-"):
		return args[0] + " " + args[1]
	}
	return args[0]
}

// calls are the calls of the named command, in order.
func (r *outcomeOfRun) calls(name string) []Event {
	var out []Event
	for _, c := range r.Calls {
		if commandName(c.Args) == name {
			out = append(out, c)
		}
	}
	return out
}

// flagName is the name of a flag argument, without dashes or value; "" for
// any other argument. caddie takes -x and --x alike.
func flagName(a string) string {
	if !strings.HasPrefix(a, "-") {
		return ""
	}
	name, _, _ := strings.Cut(strings.TrimLeft(a, "-"), "=")
	return name
}

// matches reports whether a call is the command of the pattern
// "cmd [sub] [--flag…]".
func matches(c Event, pattern string) bool {
	var name, flags []string
	for _, w := range strings.Fields(pattern) {
		if strings.HasPrefix(w, "--") {
			flags = append(flags, w)
		} else {
			name = append(name, w)
		}
	}
	for _, f := range flags {
		has := func(a string) bool { return flagName(a) == flagName(f) }
		if !slices.ContainsFunc(c.Args, has) {
			return false
		}
	}
	return commandName(c.Args) == strings.Join(name, " ")
}
