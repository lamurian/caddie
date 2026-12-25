package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/document"
)

// verifiedCount is the number of hashes stored in the workspace.
func verifiedCount(vars map[string]string) int {
	ents, _ := os.ReadDir(filepath.Join(vars["CADDIE_WORKSPACE"], ".caddie", document.VerifiedDir))
	return len(ents)
}

// Rewordings are printed and returned as notices; the exit code stays 0.
func TestVerifyReworded(t *testing.T) {
	vars, path := draftWorkspace(t, "resume-inflated.md", "resumes", acmeSlug)
	r := runCaddie(t, vars, "verify", path)
	block := "reworded (not a failure) " + path + ":7\n" +
		"  draft:   Single-handedly led and won approval for three multi-centre trials\n" +
		"  history: Lead the statistical analysis plan for three multi-centre trials\n"
	none := path + ":25\n  draft:   Graduated with distinction\n  history: (no bullet in this entry)\n"
	if r.code != exitOK || !strings.HasPrefix(r.stdout, block) || !strings.Contains(r.stdout, none) ||
		!strings.Contains(r.stdout, "\nverified "+path+": ") || verifiedCount(vars) != 1 {
		t.Fatalf("exit %d: %s%s", r.code, r.stdout, r.stderr)
	}
	out, r := verifyJSON(t, vars, path)
	first := document.Rewording{Line: 7,
		Text:    "Single-handedly led and won approval for three multi-centre trials",
		History: "Lead the statistical analysis plan for three multi-centre trials"}
	if r.code != exitOK || !out.OK || len(out.Reworded) != 3 || !reflect.DeepEqual(out.Reworded[0], first) ||
		!strings.Contains(r.stdout, `"reworded"`) {
		t.Errorf("--json: exit %d: %s", r.code, r.stdout)
	}
}

// A draft with no claims exits 1, says why and stores no hash.
func TestVerifyNoClaimsFails(t *testing.T) {
	for _, fixture := range []string{"cover-letter-opinion-only.md", ""} {
		vars, path := draftWorkspace(t, "cover-letter-opinion-only.md", "cover-letters", letterSlug)
		if fixture == "" {
			if err := os.WriteFile(path, nil, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		r := runCaddie(t, vars, "verify", path)
		if r.code != exitCheckFailed || !strings.Contains(r.stderr, "the draft states no claims") ||
			!strings.HasSuffix(r.stdout, path+": not verified: the draft states no claims\n") {
			t.Errorf("%q: exit %d: %s%s", fixture, r.code, r.stdout, r.stderr)
		}
		out, r := verifyJSON(t, vars, path)
		if r.code != exitCheckFailed || out.OK || out.Hash != "" || out.Claims != 0 ||
			out.Reworded == nil || verifiedCount(vars) != 0 {
			t.Errorf("%q --json: exit %d: %s", fixture, r.code, r.stdout)
		}
	}
}
