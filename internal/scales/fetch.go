package scales

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/lamurian/caddie/internal/posting"
	"github.com/lamurian/caddie/internal/salary"
	"github.com/lamurian/caddie/internal/source"
)

// ErrNoneFetched means that every scale tried has failed.
var ErrNoneFetched = errors.New("no pay scale could be fetched")

// errUnexpected marks a document that is not as the recipe says.
var errUnexpected = errors.New("unexpected document")

func unexpected(format string, args ...any) error {
	return fmt.Errorf("%w: %s", errUnexpected, fmt.Sprintf(format, args...))
}

// The statuses of a Result.
const (
	Fetched     = "fetched"
	Failed      = "failed"
	Unavailable = "unavailable"
)

// PDFPages is the most pages read of a document.
const PDFPages = 100

// Fetcher downloads scales.
type Fetcher struct {
	Set
	Client source.Doer
	// PDF reads a PDF; nil when pdftotext is not installed.
	PDF posting.PDFText
}

// Set is where the scales are.
type Set struct {
	Recipes string    // pay-scales/sources
	Dir     string    // where the fetched files go
	Today   time.Time // dates the files and picks the edition in force
}

// Result is what became of one scale.
type Result struct {
	Scale     string `json:"scale"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	Effective string `json:"effective,omitempty"`
	Source    string `json:"source,omitempty"`
	// Reason says why nothing was written.
	Reason string `json:"reason,omitempty"`
}

// output is a scale read, and the tables it keeps in files beside it.
type output struct {
	scale  salary.Scale
	tables map[string]any
}

var formats = map[string]func(*Fetcher, context.Context, Recipe) (output, error){
	formatICSC:      (*Fetcher).icsc,
	formatWorldBank: (*Fetcher).worldBank,
	formatADB:       (*Fetcher).adb,
}

// Fetch downloads the named scales, or all of them. One that fails does not
// stop the others and keeps its earlier file; ErrNoneFetched, with the
// results, when all that were tried failed. An unknown name or a broken
// recipe stops before anything is fetched.
func (f *Fetcher) Fetch(ctx context.Context, ids []string) ([]Result, error) {
	recipes, err := f.recipes(ids)
	if err != nil {
		return nil, err
	}
	results := make([]Result, 0, len(recipes))
	failed, tried := 0, 0
	for _, r := range recipes {
		res := f.one(ctx, r)
		if res.Status != Unavailable {
			tried++
		}
		if res.Status == Failed {
			failed++
		}
		results = append(results, res)
	}
	if tried > 0 && failed == tried {
		return results, ErrNoneFetched
	}
	return results, nil
}

func (s Set) recipes(ids []string) ([]Recipe, error) {
	if len(ids) == 0 {
		all, err := IDs(s.Recipes)
		if err != nil {
			return nil, err
		}
		if len(all) == 0 {
			return nil, fmt.Errorf("%w in %s: run caddie from the repository", ErrNoRecipe, s.Recipes)
		}
		ids = all
	}
	out := make([]Recipe, 0, len(ids))
	for _, id := range ids {
		r, err := load(s.Recipes, id)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

func (f *Fetcher) one(ctx context.Context, r Recipe) Result {
	res := Result{Scale: r.ID, Name: r.Name}
	if r.Status == salary.StatusUnavailable {
		res.Status, res.Source = Unavailable, r.Checked
		res.Reason = "no pay scale is published (checked " + r.CheckedOn + ")"
		return res
	}
	out, err := formats[r.Fetch.Format](f, ctx, r)
	if err == nil {
		out.scale.ID, out.scale.FetchedAt = r.ID, f.Today.Format(time.DateOnly)
		err = f.write(out)
	}
	if err != nil {
		res.Status, res.Reason = Failed, err.Error()
		return res
	}
	res.Status, res.Effective, res.Source = Fetched, out.scale.Effective, out.scale.Source
	return res
}

// base is the fetched scale before its figures: what the recipe says.
func base(r Recipe) salary.Scale {
	s := r.Scale
	s.Grades = map[string]salary.Grade{}
	if s.PostAdjustment != nil {
		pa := *s.PostAdjustment
		s.PostAdjustment = &pa
	}
	return s
}
