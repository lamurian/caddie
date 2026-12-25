package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/fit"
)

const fitTable = "../../testdata/fit/table.yml"

func fitWorkspace(t *testing.T) map[string]string {
	t.Helper()
	vars := workspaceWith(t, "", nil)
	copyFile(t, "../../testdata/postings/"+acmeSlug+".md",
		filepath.Join(vars["CADDIE_WORKSPACE"], "postings", acmeSlug+".md"))
	return vars
}

func TestFitCommand(t *testing.T) {
	vars := fitWorkspace(t)
	r := runCaddie(t, vars, "fit", acmeSlug, "--table", fitTable)
	var got fit.Result
	if r.code != exitOK || json.Unmarshal([]byte(r.stdout), &got) != nil {
		t.Fatalf("exit %d: %s%s", r.code, r.stdout, r.stderr)
	}
	// 3.5 of 5 musts: the invented Kubernetes line counts for nothing.
	want := fit.Counts{Total: 5, Met: 3, Partial: 1, Missing: 1, CoveragePercent: 70}
	if got.Slug != acmeSlug || got.At != "2026-10-28" || got.Must != want ||
		got.NextRound != fit.Competitive || got.Acceptance != fit.Stretch ||
		!got.Requirements[4].Downgraded || len(got.Blockers)+len(got.Unknowns) != 0 {
		t.Errorf("%+v", got)
	}
	saved, err := fit.Load(filepath.Join(vars["CADDIE_WORKSPACE"], ".caddie"), acmeSlug)
	if err != nil || !reflect.DeepEqual(saved, got) {
		t.Errorf("saved: %v: %+v", err, saved)
	}
}

// The table may come from stdin, and a global answer is evidence too.
func TestFitStdinAndAnswers(t *testing.T) {
	vars := fitWorkspace(t)
	answers := filepath.Join(vars["CADDIE_WORKSPACE"], "answers.yml")
	if err := os.WriteFile(answers, []byte("global:\n  licence: I hold a clean driving licence\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	table := "requirements:\n  - {text: Driving, level: must, status: met, evidence: a clean driving licence}\n"
	var out, errOut bytes.Buffer
	code := run([]string{"fit", "--table", "-", acmeSlug}, env{
		stdin: strings.NewReader(table), stdout: &out, stderr: &errOut,
		lookup: func(k string) (string, bool) { v, ok := vars[k]; return v, ok },
		dotenv: filepath.Join(t.TempDir(), "absent.env"),
		today:  func() string { return "2026-10-28" },
	})
	var got fit.Result
	if code != exitOK || json.Unmarshal(out.Bytes(), &got) != nil ||
		got.NextRound != fit.Strong || got.Requirements[0].Origin != fit.OriginAnswer {
		t.Fatalf("exit %d: %s%s", code, out.String(), errOut.String())
	}
}

func TestFitErrors(t *testing.T) {
	vars := fitWorkspace(t)
	bad := filepath.Join(t.TempDir(), "bad.yml")
	if err := os.WriteFile(bad, []byte("requirements:\n  - text: a\n    level: may\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		args []string
		code int
		want string
	}{
		{[]string{"fit"}, exitUsage, "fit <slug> --table"},
		{[]string{"fit", acmeSlug}, exitUsage, "fit <slug> --table"},
		{[]string{"fit", "../x", "--table", fitTable}, exitUsage, "not a posting slug"},
		{[]string{"fit", "no-such-job", "--table", fitTable}, exitNotFound, `no posting "no-such-job"`},
		{[]string{"fit", acmeSlug, "--table", bad + ".none"}, exitNotFound, "no file"},
		{[]string{"fit", acmeSlug, "--table", bad}, exitMalformed, `bad.yml:3: level "may"`},
	}
	for _, c := range cases {
		r := runCaddie(t, vars, c.args...)
		if r.code != c.code || !strings.Contains(r.stderr, c.want) || r.stdout != "" {
			t.Errorf("%v: exit %d: %s", c.args, r.code, r.stderr)
		}
	}
	state := filepath.Join(vars["CADDIE_WORKSPACE"], ".caddie")
	if _, err := fit.Load(state, acmeSlug); exitCode(err) != exitNotFound {
		t.Errorf("a failed run saved a result: %v", err)
	}
}
