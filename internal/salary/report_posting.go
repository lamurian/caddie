package salary

import (
	"cmp"

	"github.com/lamurian/caddie/internal/paydata"
)

const notStated = "not stated"

// posted is the salary the posting states, as posting save recorded it.
func (b *builder) posted() {
	p := b.in.Posting
	low, high := cmp.Or(p.SalaryMin, p.SalaryMax), cmp.Or(p.SalaryMax, p.SalaryMin)
	if low <= 0 {
		b.miss(KindPosting, "the posting", "the posting states no salary", p.URL)
		return
	}
	f := Figure{
		Kind: KindPosting, Source: "the posting", URL: p.URL,
		Date:     cmp.Or(p.CheckedAt, p.SavedAt, notStated),
		Currency: cmp.Or(p.SalaryCurrency, notStated), Period: cmp.Or(p.SalaryPeriod, notStated),
		Basis: paydata.Unknown,
		Range: &paydata.Range{Low: float64(low), High: float64(high), Of: "as the posting states it"},
		Notes: []string{"the posting's gross or net basis was not recorded"},
	}
	if p.URL == "" {
		f.Notes = append(f.Notes, "the posting was pasted: there is no URL")
	}
	b.add(f)
}
