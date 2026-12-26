package source

import (
	"regexp"
	"strings"
	"time"
)

// The labels careers pages give each field, the most specific first.
var (
	gradeNames = []string{"position grade", "job grade", "grade level", "post grade", "grade",
		"job level", "level"}
	locationNames = []string{"duty station", "location", "primary location", "job location",
		"work location", "place of work"}
	otherLocationNames = []string{"other locations"}
	contractNames      = []string{"contract type", "type of contract", "appointment type",
		"type of appointment", "contractual arrangement", "contract", "appointment",
		"contract duration", "term duration", "duration of contract", "expected duration"}
	deadlineNames = []string{"closing date", "application deadline", "deadline for applications",
		"deadline", "apply by", "apply before", "closing date for applications", "last date to apply",
		"applications close", "applications close on", "applications must be received by"}
)

var (
	// contractSaid is a sentence naming the kind of appointment.
	contractSaid = regexp.MustCompile(`(?i)\bthis (?:is|position is|appointment is|role is) an? ` +
		`((?:fixed[- ]term|short[- ]term|temporary|permanent|continuing|open[- ]ended) ` +
		`(?:appointment|contract|position))\b`)
	// statedOrder is a numeric date followed by the order of its parts.
	statedOrder   = regexp.MustCompile(`(\d{1,2}/\d{1,2}/\d{4})\s*\((MM/DD/YYYY|DD/MM/YYYY)\)`)
	vacancyPrefix = regexp.MustCompile(`(?i)^\s*(?:job )?vacancy\s*:\s*`)
)

// fillLabelled adds what the labelled rows of the description, then of the
// page around it, state. Structured data already read keeps its location; a
// labelled contract or closing date wins, being what a reader is shown.
func fillLabelled(j *Job, description, page string) {
	pairs := append(labels(description), labels(page)...)
	asIs := func(s string) string { return s }
	j.Grade = firstNonEmpty(j.Grade, firstLabelled(pairs, gradeNames, LabelGrade))
	if j.Location == "" {
		j.Location = firstLabelled(pairs, locationNames, asIs)
		if other := firstLabelled(pairs, otherLocationNames, asIs); j.Location != "" && other != "" {
			j.Location += "; " + other
		}
	}
	said := ""
	if m := contractSaid.FindStringSubmatch(Text(description)); m != nil {
		said = m[1]
	}
	j.Contract = firstNonEmpty(firstLabelled(pairs, contractNames, asIs), j.Contract, said)
	j.Deadline = firstNonEmpty(firstLabelled(pairs, deadlineNames, labelledDate), j.Deadline)
}

// labelledDate reads a closing date. A numeric date counts only when the
// page says which number is the month.
func labelledDate(value string) string {
	if m := statedOrder.FindStringSubmatch(value); m != nil {
		layout := "1/2/2006"
		if m[2] == "DD/MM/YYYY" {
			layout = "2/1/2006"
		}
		if t, err := time.Parse(layout, m[1]); err == nil {
			return t.Format("2006-01-02")
		}
		return ""
	}
	return findDate(value)
}

// jobTitle drops the "Vacancy:" some sites put before a title.
func jobTitle(title string) string {
	return strings.TrimSpace(vacancyPrefix.ReplaceAllString(title, ""))
}

// Expand completes a location that names only the headquarters with the
// portal's `headquarters`, when the text says the headquarters is there.
func (p Portal) Expand(location, text string) string {
	city, _, _ := strings.Cut(p.Headquarters, ",")
	lower := strings.ToLower(location)
	if city == "" || !strings.Contains(lower, "headquarters") || strings.Contains(lower, strings.ToLower(city)) {
		return location
	}
	said := regexp.MustCompile(`(?i)headquarters[^.]{0,40}\b(?:in|at) ` + regexp.QuoteMeta(city) + `\b`)
	if !said.MatchString(text) {
		return location
	}
	return location + ", " + p.Headquarters
}
