package source

import (
	"context"
	"reflect"
	"testing"
)

// boilerplateTerms all occur in the "About us" text every job on the
// Initrode and Initech boards repeats.
var boilerplateTerms = []string{"digital health", "health informatics"}

// On a company board only the title and the department or team are
// matched, so boilerplate in every description does not match every job.
func TestBoardsIgnoreBoilerplateDescriptions(t *testing.T) {
	fake := newFake(t, map[string]string{
		"https://boards-api.greenhouse.io/v1/boards/initrode/jobs?content=true": "greenhouse-initrode.json",
		"https://api.lever.co/v0/postings/initech?mode=json":                    "lever-initech.json",
	})
	cases := []struct {
		src  Source
		want []string
	}{
		// 902 by title, 903 by department; 901 and 904 only by boilerplate.
		{&greenhouse{client: fake, boards: []string{"initrode"}},
			[]string{"greenhouse-board:902", "greenhouse-board:903"}},
		// The analyst by team; the counsel only by boilerplate.
		{&lever{client: fake, boards: []string{"initech"}},
			[]string{"lever-board:aaaaaaaa-1111-4222-8333-000000000002"}},
	}
	for _, c := range cases {
		jobs, err := c.src.Search(context.Background(), boilerplateTerms)
		if err != nil {
			t.Fatal(err)
		}
		if got := ids(jobs); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %v, want %v", c.src.Name(), got, c.want)
		}
	}
}
