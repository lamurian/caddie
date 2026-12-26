package availability

import (
	"testing"

	"github.com/lamurian/caddie/internal/source"
)

// A job past its "apply before" date is closed.
func TestAssessApplyBeforePassed(t *testing.T) {
	page := &Page{URL: "https://jobs.example.org/1",
		Detail: source.Detail{Text: "Apply before 15 March 2027"}}
	got := Assess(Input{Job: source.Job{URL: page.URL}, Page: page, Today: "2027-03-16"})
	if got.Status != Closed || got.Deadline != "2027-03-15" {
		t.Errorf("%+v", got)
	}
}
