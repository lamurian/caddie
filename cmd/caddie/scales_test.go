package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/scales"
)

func scaleEntries(t *testing.T, vars map[string]string) map[string]scales.Entry {
	t.Helper()
	r := runCaddie(t, vars, "scales", "list")
	var got struct{ Scales []scales.Entry }
	if r.code != exitOK || json.Unmarshal([]byte(r.stdout), &got) != nil {
		t.Fatalf("exit %d: %s%s", r.code, r.stdout, r.stderr)
	}
	out := map[string]scales.Entry{}
	for _, e := range got.Scales {
		out[e.Scale] = e
	}
	return out
}

func TestScalesList(t *testing.T) {
	vars := salaryWorkspace(t)
	got := scaleEntries(t, vars)
	un := got["un-common-system"]
	if len(got) != 5 || !un.Fetched || un.Effective != "2026-01-01" || un.FetchedAt == "" || un.Source == "" ||
		un.Warnings != nil {
		t.Errorf("%+v", got)
	}
	if isdb := got["islamic-development-bank"]; isdb.Fetched || isdb.Status != "unavailable" {
		t.Errorf("%+v", isdb)
	}
}

// Every request gets a 404 here: all sources failing is exit 8, the results
// are still printed, and the earlier files stay.
func TestScalesFetchErrors(t *testing.T) {
	vars := salaryWorkspace(t)
	r := runCaddie(t, vars, "scales", "fetch")
	if r.code != exitExternal || !strings.Contains(r.stdout, `"status": "failed"`) ||
		!strings.Contains(r.stdout, "install poppler-utils") ||
		!strings.Contains(r.stderr, "no pay scale could be fetched") {
		t.Errorf("exit %d: %s%s", r.code, r.stdout, r.stderr)
	}
	if !scaleEntries(t, vars)["world-bank-group"].Fetched {
		t.Error("a failed fetch removed an earlier file")
	}
	cases := []struct {
		args []string
		code int
		want string
	}{
		{[]string{"scales"}, exitUsage, "scales fetch"},
		{[]string{"scales", "pull"}, exitUsage, "scales fetch"},
		{[]string{"scales", "list", "x"}, exitUsage, "unexpected argument"},
		{[]string{"scales", "fetch", "no-such-scale"}, exitNotFound, "no pay scale recipe"},
		{[]string{"scales", "fetch", "islamic-development-bank"}, exitOK, ""},
	}
	for _, c := range cases {
		r := runCaddie(t, vars, c.args...)
		if r.code != c.code || !strings.Contains(r.stderr, c.want) {
			t.Errorf("%v: exit %d: %s", c.args, r.code, r.stderr)
		}
	}
}
