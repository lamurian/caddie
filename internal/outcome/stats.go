package outcome

import (
	"fmt"

	"github.com/lamurian/caddie/internal/memory"
)

// MinDecided is how many decided applications the user's own rate needs
// (ADR 0035).
const MinDecided = 20

// unknownBand counts applications logged without a fit result.
const unknownBand = "unknown"

// ladder ranks the stages that are progress; the others only end.
var ladder = map[Stage]int{Applied: 0, Test: 1, Interview: 2, Offer: 3, Accepted: 4}

// Stats counts applications: every slug with a logged outcome. Rate is
// empty below MinDecided decided ones, and Note then says how many are
// missing. It is always counts, never a percentage.
type Stats struct {
	Applications    int              `json:"applications"`
	ByFurthestStage map[Stage]int    `json:"by_furthest_stage"`
	ByNextRound     map[string]int   `json:"by_next_round"`
	Decided         int              `json:"decided"`
	Rate            string           `json:"rate"`
	Note            string           `json:"note"`
	Problems        []memory.Problem `json:"problems"`
}

// application is one slug's history boiled down.
type application struct {
	furthest, last Stage
	band           string
}

// reachedInterview is true from an interview on.
func (a application) reachedInterview() bool { return ladder[a.furthest] >= ladder[Interview] }

// decided: the process ended, or got far enough to count either way.
func (a application) decided() bool { return a.last.ends() || a.reachedInterview() }

// Stats summarises the log.
func (l Log) Stats() Stats {
	s := Stats{Problems: l.Problems,
		ByFurthestStage: map[Stage]int{Applied: 0, Test: 0, Interview: 0, Offer: 0, Accepted: 0},
		ByNextRound: map[string]int{"strong": 0, "competitive": 0, "stretch": 0,
			"unlikely": 0, unknownBand: 0}}
	reached := 0
	for _, a := range l.applications() {
		s.Applications++
		s.ByFurthestStage[a.furthest]++
		s.ByNextRound[a.band]++
		if !a.decided() {
			continue
		}
		s.Decided++
		if a.reachedInterview() {
			reached++
		}
	}
	if s.Decided >= MinDecided {
		s.Rate = fmt.Sprintf("%d of %d reached interview", reached, s.Decided)
		return s
	}
	s.Note = fmt.Sprintf("your own rate needs %d decided applications: %d so far, %d more to go",
		MinDecided, s.Decided, MinDecided-s.Decided)
	return s
}

func (l Log) applications() map[string]application {
	out := map[string]application{}
	for _, e := range l.Entries {
		a, ok := out[e.Slug]
		if !ok {
			a = application{furthest: Applied, band: unknownBand}
		}
		a.last = e.Stage
		if ladder[e.Stage] > ladder[a.furthest] {
			a.furthest = e.Stage
		}
		if e.Stage == Applied && e.NextRound != "" {
			a.band = e.NextRound
		}
		out[e.Slug] = a
	}
	return out
}
