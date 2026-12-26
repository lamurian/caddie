package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/paydata"
	"github.com/lamurian/caddie/internal/salary"
)

// salaryWorkspace holds the acme posting, the recipes and fictional fetched
// scales; its requests all get 404.
func salaryWorkspace(t *testing.T) map[string]string {
	t.Helper()
	vars := fitWorkspace(t)
	root := vars["CADDIE_WORKSPACE"]
	for to, from := range map[string]string{
		"pay-scales": "pay-scales", "portals": "portals", ".caddie/pay-scales": "testdata/scales/fetched",
	} {
		if err := os.CopyFS(filepath.Join(root, to), os.DirFS("../../"+from)); err != nil {
			t.Fatal(err)
		}
	}
	return vars
}

func TestSalaryCommand(t *testing.T) {
	vars := salaryWorkspace(t)
	r := runCaddie(t, vars, "salary", acmeSlug, "--country", "NL")
	var got salary.Report
	if r.code != exitOK || json.Unmarshal([]byte(r.stdout), &got) != nil {
		t.Fatalf("exit %d: %s%s", r.code, r.stdout, r.stderr)
	}
	// One source answers: the posting. The others say why they did not.
	if got.Slug != acmeSlug || got.At != "2026-10-28" || len(got.Figures) != 1 ||
		got.Figures[0].Range.Low != 75000 || len(got.Missing) != 3 || got.Advice != "" {
		t.Errorf("%+v", got)
	}
	saved, err := salary.LoadReport(filepath.Join(vars["CADDIE_WORKSPACE"], ".caddie"), acmeSlug)
	if err != nil || saved.Job != got.Job || len(saved.Missing) != 3 {
		t.Errorf("saved: %v: %+v", err, saved)
	}
}

func TestSalaryErrors(t *testing.T) {
	vars := salaryWorkspace(t)
	cases := []struct {
		args []string
		code int
		want string
	}{
		{[]string{"salary"}, exitUsage, "salary <slug>"},
		{[]string{"salary", "../x"}, exitUsage, "not a posting slug"},
		{[]string{"salary", "no-such-job"}, exitNotFound, `no posting "no-such-job"`},
		{[]string{"salary", acmeSlug, "--isco", "x"}, exitUsage, "--isco"},
		{[]string{"salary", acmeSlug, "--country", "NLD"}, exitUsage, "--country"},
	}
	for _, c := range cases {
		r := runCaddie(t, vars, c.args...)
		if r.code != c.code || !strings.Contains(r.stderr, c.want) || r.stdout != "" {
			t.Errorf("%v: exit %d: %s", c.args, r.code, r.stderr)
		}
	}
}

// A broken scale file that a portal names is a configuration error.
func TestSalaryBadScale(t *testing.T) {
	vars := salaryWorkspace(t)
	root := vars["CADDIE_WORKSPACE"]
	posting := "---\nslug: who-job\ntitle: Analyst\ncompany: WHO\nsource: portal:who\nstatus: saved\n---\n"
	for path, data := range map[string]string{
		"postings/who-job.md":                     posting,
		".caddie/pay-scales/un-common-system.yml": "name: broken\n",
	} {
		if err := os.WriteFile(filepath.Join(root, path), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	r := runCaddie(t, vars, "salary", "who-job")
	if r.code != exitConfig || !strings.Contains(r.stderr, "un-common-system") {
		t.Errorf("exit %d: %s", r.code, r.stderr)
	}
}

func TestSalaryExitCodes(t *testing.T) {
	cases := map[error]int{
		salary.ErrInput: exitUsage, paydata.ErrInput: exitUsage,
		salary.ErrBadScale: exitConfig, paydata.ErrNotConfigured: exitConfig,
		salary.ErrNoScale: exitNotFound, salary.ErrUnknownGrade: exitNotFound,
		salary.ErrNotCovered: exitNotFound, salary.ErrNotFound: exitNotFound,
		paydata.ErrNoData: exitNotFound, salary.ErrExcluded: exitRefused,
	}
	for err, code := range cases {
		if got := exitCode(fmt.Errorf("x: %w", err)); got != code {
			t.Errorf("exitCode(%v) = %d, want %d", err, got, code)
		}
	}
}
