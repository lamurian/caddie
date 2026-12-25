package source

import "testing"

func TestDeadlineWordings(t *testing.T) {
	for _, text := range []string{
		"Apply before 15 March 2027.",
		"Apply before: March 15, 2027",
		"Apply before Monday, 15 March 2027",
		"Please apply by 15 March 2027",
		"Apply no later than 2027-03-15",
		"Apply online before 15 Mar 2027",
		"Applications close on 15 March 2027",
		"Applications will close on 15 March 2027",
		"Closing date for applications: 15 March 2027",
		"Closing date for the receipt of applications is 15 March 2027",
		"Deadline for applications: 15-Mar-2027",
		"Deadline for submission of applications is: 15 March 2027",
		"Last date to apply: 15 March 2027",
		"Last day for receipt of applications - 15 March 2027",
		"Applications must be received by 15 March 2027",
		"Applications must be received no later than 15 March 2027",
		"Applications should be submitted before 15 March 2027",
	} {
		if got := Deadline(text); got != "2027-03-15" {
			t.Errorf("Deadline(%q) = %q", text, got)
		}
	}
}

func TestDeadlineIgnoresOtherDates(t *testing.T) {
	for _, text := range []string{
		"Applicants starting before 1 March 2027 are preferred.",
		"Posted on 3 November 2026",
		"Interviews by 10 January 2027",
		"The role must be filled by 1 March 2027",
		"Reapply before 1 March 2027",
		"Reports are due; we apply the 2027 budget from 1 March 2027",
		"Applications received after 1 March 2027 wait for the next round.",
		"The contract closes on 31 December 2027",
	} {
		if got := Deadline(text); got != "" {
			t.Errorf("Deadline(%q) = %q", text, got)
		}
	}
}

// Oracle-style pages label the field.
func TestDeadlineLabels(t *testing.T) {
	for _, label := range []string{"Apply Before", "Last date to apply", "Closing date for applications",
		"Applications close on"} {
		var j Job
		fillLabelled(&j, "", "<table><tr><td>"+label+"</td><td>15 March 2027</td></tr></table>")
		if j.Deadline != "2027-03-15" {
			t.Errorf("%q: %q", label, j.Deadline)
		}
	}
}
