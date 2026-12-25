package outcome

import (
	"os"
	"reflect"
	"testing"
)

func TestReadLogProblems(t *testing.T) {
	l := newWS(t)
	write(t, l, ".caddie/"+File, `{"slug":"a","stage":"applied","at":"2026-10-01"}
not json

{"stage":"applied","at":"2026-10-01"}
{"slug":"a","stage":"hired","at":"2026-10-02"}
{"slug":"a","stage":"test","at":"soon"}
{"slug":"a","stage":"test","at":"2026-10-03"}`)
	log, err := ReadLog(l.State)
	if err != nil {
		t.Fatal(err)
	}
	var lines []int
	for _, p := range log.Problems {
		lines = append(lines, p.Line)
	}
	if !reflect.DeepEqual(lines, []int{2, 3, 4, 5, 6}) || len(log.Entries) != 2 {
		t.Errorf("problem lines %v, entries %+v", lines, log.Entries)
	}
	// The next line does not fuse with the one that lacks a newline.
	if err := appendEntry(l.State, Entry{Slug: "a", Stage: Offer, At: "2026-10-04", Note: "<ok>"}); err != nil {
		t.Fatal(err)
	}
	log, err = ReadLog(l.State)
	if err != nil || len(log.Entries) != 3 || log.Entries[2].Note != "<ok>" {
		t.Errorf("after append: %+v, %v", log.Entries, err)
	}
}

func TestAppendFormat(t *testing.T) {
	state := t.TempDir() + "/state"
	e := Entry{Slug: "a", Stage: Applied, At: "2026-12-25", NextRound: "competitive", Acceptance: "stretch"}
	if err := appendEntry(state, e); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(Path(state))
	want := `{"slug":"a","stage":"applied","at":"2026-12-25","next_round":"competitive","acceptance":"stretch","note":""}` + "\n"
	if err != nil || string(data) != want {
		t.Errorf("line %q, %v", data, err)
	}
}

func TestClosed(t *testing.T) {
	var log Log
	for slug, stages := range map[string][]Stage{
		"open": {Applied, Interview}, "rejected": {Applied, Rejected}, "quiet": {Applied, NoReply},
		"answered": {Applied, NoReply, Test}, "accepted": {Accepted}, "withdrawn": {Withdrawn},
	} {
		for _, s := range stages {
			log.Entries = append(log.Entries, Entry{Slug: slug, Stage: s})
		}
	}
	want := map[string]bool{"open": false, "rejected": true, "quiet": true,
		"answered": false, "accepted": true, "withdrawn": true}
	if got := log.Closed(); !reflect.DeepEqual(got, want) {
		t.Errorf("closed %v, want %v", got, want)
	}
}
