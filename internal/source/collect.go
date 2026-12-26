package source

import (
	"context"
	"errors"
	"fmt"
)

// Collect asks one source for its jobs. A skipped board of a source with
// several is a notice beside the other boards' jobs; a source that fails
// altogether is a notice and ok is false.
func Collect(ctx context.Context, s Source, terms []string) (jobs []Job, notices []string, ok bool) {
	jobs, err := s.Search(ctx, terms)
	var p *partial
	if errors.As(err, &p) {
		return jobs, p.notices, true
	}
	if err != nil {
		return nil, []string{fmt.Sprintf("%s: skipped: %v", s.Name(), err)}, false
	}
	return jobs, nil, true
}
