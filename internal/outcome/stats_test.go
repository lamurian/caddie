package outcome

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// logOf builds a log of n applications per history.
func logOf(histories map[int][]Stage) Log {
	var log Log
	for n, stages := range histories {
		for i := range n {
			for _, s := range stages {
				e := Entry{Slug: fmt.Sprintf("%d-%d-%d", n, len(stages), i), Stage: s}
				if s == Applied {
					e.NextRound = "stretch"
				}
				log.Entries = append(log.Entries, e)
			}
		}
	}
	return log
}

func TestStatsCounts(t *testing.T) {
	log := logOf(map[int][]Stage{1: {Applied, Interview, Test}, 2: {Applied}, 3: {Applied, Test, Rejected}})
	log.Entries = append(log.Entries, Entry{Slug: "v2", Stage: Offer})
	s := log.Stats()
	if s.Applications != 7 || s.Decided != 5 || s.Rate != "" {
		t.Errorf("stats %+v", s)
	}
	stages := map[Stage]int{Applied: 2, Test: 3, Interview: 1, Offer: 1, Accepted: 0}
	bands := map[string]int{"strong": 0, "competitive": 0, "stretch": 6, "unlikely": 0, "unknown": 1}
	if !reflect.DeepEqual(s.ByFurthestStage, stages) || !reflect.DeepEqual(s.ByNextRound, bands) {
		t.Errorf("by stage %v, by band %v", s.ByFurthestStage, s.ByNextRound)
	}
}

// The user's own rate appears only from 20 decided applications, as counts.
func TestStatsRateThreshold(t *testing.T) {
	// 6 interviewed + 13 without reply = 19 decided; 5 still open.
	histories := map[int][]Stage{6: {Applied, Interview}, 13: {Applied, NoReply}, 5: {Applied, Test}}
	s := logOf(histories).Stats()
	if s.Decided != 19 || s.Rate != "" || !strings.Contains(s.Note, "19 so far, 1 more to go") {
		t.Errorf("19 decided: %+v", s)
	}
	histories[1] = []Stage{Applied, Withdrawn}
	s = logOf(histories).Stats()
	if s.Decided != 20 || s.Rate != "6 of 20 reached interview" || s.Note != "" {
		t.Errorf("20 decided: %+v", s)
	}
	if strings.Contains(s.Rate+s.Note, "%") {
		t.Errorf("a percentage: %+v", s)
	}
}
