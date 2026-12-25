package salary

import (
	"context"
	"fmt"
	"slices"

	"github.com/lamurian/caddie/internal/paydata"
)

const eurostatName = "Eurostat Structure of Earnings Survey"

// notEmployees are the kinds of post an employee earnings survey says nothing
// about.
var notEmployees = []string{
	"consultancy", "short-term-consultant", "individual-contractor", "independent-contractor",
	"internship", "volunteer",
}

// unpaidByWage reports the kind of a post that is not salaried employment. A
// "consultant" in the title alone counts only where the employer has pay
// scales: elsewhere it is often the name of a salaried job.
func (b *builder) unpaidByWage() (string, bool) {
	p := b.in.Posting
	for _, k := range kindsOf(b.extendedTerm, p.Contract, p.Title, "") {
		jobName := k.fromTitle && k.name == "consultancy" && len(b.portal.PayScales) == 0
		if !jobName && slices.Contains(notEmployees, k.name) {
			return k.name, true
		}
	}
	return "", false
}

// survey adds Eurostat's earnings by occupation group and country.
func (b *builder) survey(ctx context.Context) error {
	job := b.report.Job
	reason := ""
	switch kind, unwaged := b.unpaidByWage(); {
	case unwaged:
		reason = fmt.Sprintf("it surveys employees' earnings, which say nothing about pay for %s", kind)
	case job.Country == "":
		reason = noCountry(job.Location)
	case job.ISCO == "":
		reason = "the title does not tell the occupation group; pass --isco <ISCO-08 code>"
	}
	if reason != "" {
		b.miss(KindSurvey, eurostatName, reason, "")
		return nil
	}
	e := paydata.Eurostat{Client: b.in.Client, Now: b.now}
	figures, err := e.Earnings(ctx, job.Country, job.ISCO)
	if err != nil {
		return b.gap(KindSurvey, eurostatName, err)
	}
	for _, pf := range figures {
		f := payFigure(KindSurvey, pf)
		f.Notes = append(f.Notes, "survey figures are broad: context, not a negotiation target")
		if b.in.ISCO == "" {
			f.Notes = append(f.Notes, "the occupation group was assumed from the job title")
		}
		b.add(f)
	}
	return nil
}
