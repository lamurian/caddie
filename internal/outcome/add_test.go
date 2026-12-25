package outcome

import (
	"errors"
	"io/fs"
	"reflect"
	"testing"

	"github.com/lamurian/caddie/internal/fit"
	"github.com/lamurian/caddie/internal/workspace"
)

func TestAddAppliedArchives(t *testing.T) {
	l := newWS(t)
	post(t, l, "postings", slug, workspace.StatusSaved, "")
	bandsFor(t, l, slug)
	write(t, l, "briefings/"+slug+".md", "brief")
	write(t, l, "emails/"+slug+"-application.md", "mail")
	r := request(slug, Applied)
	r.On, r.Note = "2026-10-20", "  by email  "
	res, err := Add(l, r)
	if err != nil {
		t.Fatal(err)
	}
	want := Entry{Slug: slug, Stage: Applied, At: "2026-10-20", NextRound: "competitive",
		Acceptance: "stretch", Note: "by email"}
	if res.Entry != want || res.Posting != "applied/"+slug+".md" || res.FollowUpAfter != "2026-11-03" {
		t.Errorf("result %+v", res)
	}
	got := files(t, l)
	for _, name := range []string{"applied/" + slug + ".md", "applied/" + slug + "/briefing.md",
		"applied/" + slug + "/emails/" + slug + "-application.md"} {
		if _, ok := got[name]; !ok {
			t.Errorf("missing %s", name)
		}
	}
	log, err := ReadLog(l.State)
	if err != nil || !reflect.DeepEqual(log.Entries, []Entry{want}) {
		t.Errorf("log %+v, %v", log.Entries, err)
	}
}

// A slug that is a prefix of another never takes the other's emails, even
// when the other's slug ends like a kind.
func TestAddAppliedLeavesOtherSlugsEmails(t *testing.T) {
	l := newWS(t)
	post(t, l, "postings", slug, workspace.StatusRendered, "")
	mine := []string{slug + "-enquiry.md", slug + "-thank-you.md"}
	others := []string{slug + "-2-enquiry.md", slug + "-application-follow-up.md",
		slug + "-negotiation-team-enquiry.md", slug + "-note.md"}
	for _, name := range append(append([]string{}, mine...), others...) {
		write(t, l, "emails/"+name, name)
	}
	if _, err := Add(l, request(slug, Applied)); err != nil {
		t.Fatal(err)
	}
	got := files(t, l)
	for _, name := range mine {
		if got["applied/"+slug+"/emails/"+name] != name {
			t.Errorf("%s not archived", name)
		}
	}
	for _, name := range others {
		if got["emails/"+name] != name {
			t.Errorf("%s was taken", name)
		}
	}
}

// If the line cannot be written nothing moves.
func TestAddAppliedRollsBack(t *testing.T) {
	l := newWS(t)
	post(t, l, "postings", slug, workspace.StatusTailored, "")
	write(t, l, "resumes/"+slug+".md", "resume")
	write(t, l, "emails/"+slug+"-enquiry.md", "mail")
	before := files(t, l)
	record = func(string, Entry) error { return fs.ErrPermission }
	t.Cleanup(func() { record = appendEntry })
	if _, err := Add(l, request(slug, Applied)); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("err %v", err)
	}
	if after := files(t, l); !reflect.DeepEqual(after, before) {
		t.Errorf("workspace changed:\n%v\nwant\n%v", after, before)
	}
}

// add runs one stage and checks the error.
func add(t *testing.T, l workspace.Layout, name string, stage Stage, want error) {
	t.Helper()
	if _, err := Add(l, request(name, stage)); !errors.Is(err, want) || (want == nil && err != nil) {
		t.Errorf("%s %s: err %v, want %v", name, stage, err, want)
	}
}

func TestAddOrder(t *testing.T) {
	l := newWS(t)
	post(t, l, "postings", slug, workspace.StatusSaved, "")
	add(t, l, slug, Interview, ErrState) // not applied yet
	add(t, l, slug, Applied, nil)
	add(t, l, slug, Applied, ErrState) // twice
	for _, s := range []Stage{Offer, Interview, Test, Interview, NoReply, Test, Rejected} {
		add(t, l, slug, s, nil)
	}
	for _, s := range Stages {
		add(t, l, slug, s, ErrState) // nothing follows rejected
	}
	for _, final := range []Stage{Accepted, Withdrawn} {
		name := "role-" + string(final)
		post(t, l, "applied", name, workspace.StatusApplied, "2026-10-01")
		add(t, l, name, final, nil)
		add(t, l, name, NoReply, ErrState)
	}
}

// v2 archives: applied_at stands in for the `applied` line; a manual/
// posting without it can be recorded as applied, and stays where it is.
func TestAddOnOldArchives(t *testing.T) {
	l := newWS(t)
	post(t, l, "applied", "old", workspace.StatusApplied, "2026-09-01")
	post(t, l, "manual", "by-hand", workspace.StatusManual, "")
	add(t, l, "old", Applied, ErrState)
	add(t, l, "old", Interview, nil)
	add(t, l, "by-hand", Interview, ErrState)
	res, err := Add(l, request("by-hand", Applied))
	if err != nil || res.Posting != "manual/by-hand.md" || len(res.Moved) != 0 || res.NextRound != "" {
		t.Fatalf("%+v, %v", res, err)
	}
	if _, ok := files(t, l)["manual/by-hand.md"]; !ok {
		t.Error("manual posting moved")
	}
	add(t, l, "by-hand", Interview, nil)
}

func TestAddRefusals(t *testing.T) {
	l := newWS(t)
	post(t, l, "postings", slug, workspace.StatusSaved, "")
	cases := map[string]func(*Request){
		"stage":    func(r *Request) { r.Stage = "hired" },
		"format":   func(r *Request) { r.On = "2026-1-5" },
		"no date":  func(r *Request) { r.On = "yesterday" },
		"future":   func(r *Request) { r.On = "2026-10-29" },
		"two line": func(r *Request) { r.Note = "a\nb" },
	}
	for name, edit := range cases {
		r := request(slug, Applied)
		edit(&r)
		if _, err := Add(l, r); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: err %v", name, err)
		}
	}
	add(t, l, "nope", Applied, ErrNotFound)
	write(t, l, ".caddie/"+fit.Dir+"/"+slug+".json", "not json")
	add(t, l, slug, Applied, fit.ErrMalformed)
	got := files(t, l)
	if _, ok := got[".caddie/"+File]; ok || got["postings/"+slug+".md"] == "" {
		t.Errorf("a refusal wrote or moved something: %v", got)
	}
}
