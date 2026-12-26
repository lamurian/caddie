package fit

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestParseFixture(t *testing.T) {
	data, err := os.ReadFile("../../testdata/fit/table.yml")
	if err != nil {
		t.Fatal(err)
	}
	tb, err := Parse("table.yml", data)
	if err != nil || len(tb.Requirements) != 7 || len(tb.Needs) != 2 || !tb.Requirements[2].Dealbreaker {
		t.Fatalf("%v: %+v", err, tb)
	}
}

func TestParseErrors(t *testing.T) {
	const req = "requirements:\n  - text: a\n    level: must\n    status: met\n"
	const need = req + "needs:\n  - need: visa\n    kind: visa\n    importance: required\n    status: met\n"
	edit := func(s, old, new string) string { return strings.Replace(s, old, new, 1) }
	cases := []struct{ table, want string }{
		{"", "t.yml:1: the requirement list is empty"},
		{"requirements: []\n", "t.yml:1: the requirement list is empty"},
		{"needs: []\n", "t.yml:1: the requirement list is empty"},
		{edit(req, "must", "desirable"), "t.yml:2: no requirement has level: must"},
		{req + "extra: 1\n", "line 5: field extra not found"},
		{req + "    origin: history\n", "line 5: field origin not found"},
		{req + "    dealbreaker: maybe\n", "line 5"},
		{req + "---\nneeds: []\n", "only one YAML document"},
		{req + "  -\n", "t.yml:5: empty requirement"},
		{edit(req, "text: a", "text: ' '"), "t.yml:2: requirement needs a text"},
		{edit(req, "must", "should"), `t.yml:3: level "should": want must, desirable`},
		{edit(req, "met", "yes"), `t.yml:4: status "yes"`},
		{edit(req, "    status: met\n", ""), `t.yml:2: status ""`},
		{edit(need, "need: visa", "need: ''"), "t.yml:6: a need needs"},
		{edit(need, "kind: visa", "kind: money"), `t.yml:7: kind "money"`},
		{edit(need, "required", "vital"), `t.yml:8: importance "vital"`},
		{edit(need, "    status: met\n  - need", "    status: partial\n  - need"), ""},
		{need + "  - need: b\n    kind: career\n    importance: helpful\n    status: partial\n",
			`t.yml:13: status "partial": want met, missing, unknown`},
		{need + "  -\n", "t.yml:10: empty need"},
		{"requirements: [\n", "line 1"},
	}
	for _, c := range cases {
		_, err := Parse("t.yml", []byte(c.table))
		if c.want == "" {
			if err != nil {
				t.Errorf("%q: %v", c.table, err)
			}
			continue
		}
		if !errors.Is(err, ErrMalformed) || !strings.Contains(err.Error(), c.want) ||
			strings.Contains(err.Error(), "\n") {
			t.Errorf("%q: %v, want %q", c.table, err, c.want)
		}
	}
}
