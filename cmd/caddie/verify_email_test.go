package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/document"
)

// emailWorkspace is a workspace with the Acme posting in postingDir and
// body written to emails/<name>.md, whose path it returns.
func emailWorkspace(t *testing.T, postingDir, name, body string) (map[string]string, string) {
	t.Helper()
	vars := workspaceWith(t, "", nil)
	root := vars["CADDIE_WORKSPACE"]
	copyFile(t, "../../testdata/postings/"+acmeSlug+".md", filepath.Join(root, postingDir, acmeSlug+".md"))
	path := filepath.Join(root, "emails", name+".md")
	writeFile(t, path, body)
	return vars, path
}

const roleEmail = "Subject: Application for the Senior Data Scientist role\n\n" +
	"Dear Hiring Manager,\n\nI am writing about the role at Acme.\n\nKind regards,\n"

func TestVerifyEmailKindsFindPosting(t *testing.T) {
	for _, kind := range []string{"enquiry", "application", "follow-up", "thank-you", "negotiation"} {
		for _, dir := range []string{"postings", "applied", "manual"} {
			vars, path := emailWorkspace(t, dir, acmeSlug+"-"+kind, roleEmail)
			out, r := verifyJSON(t, vars, path)
			if r.code != exitOK || !out.OK || out.Hash == "" || len(out.Notices) != 0 {
				t.Errorf("%s in %s: exit %d: %+v", kind, dir, r.code, out)
			}
		}
	}
}

// The answers are those of the email's posting, however emails/ is named.
func TestVerifyEmailAnswers(t *testing.T) {
	vars, path := emailWorkspace(t, "postings", acmeSlug+"-follow-up", "I can start on 1 January 2027.\n")
	root := vars["CADDIE_WORKSPACE"]
	writeFile(t, filepath.Join(root, "answers.yml"),
		"posting:\n  "+acmeSlug+":\n    start_date: \"2027-01-01\"\n")
	t.Chdir(filepath.Dir(path))
	if out, r := verifyJSON(t, vars, filepath.Base(path)); r.code != exitOK || !out.OK {
		t.Errorf("exit %d: %+v", r.code, out)
	}
}

func TestVerifyEmailUnknownKind(t *testing.T) {
	vars, path := emailWorkspace(t, "postings", acmeSlug+"-reminder", roleEmail)
	for _, p := range []string{path, filepath.Join(filepath.Dir(path), "absent.md")} {
		r := runCaddie(t, vars, "verify", p)
		if r.code != exitUsage || r.stdout != "" ||
			!strings.Contains(r.stderr, "enquiry|application|follow-up|thank-you|negotiation") {
			t.Errorf("%s: exit %d: %s%s", p, r.code, r.stdout, r.stderr)
		}
	}
	if _, err := os.Stat(filepath.Join(vars["CADDIE_WORKSPACE"], ".caddie", "verified")); err == nil {
		t.Error("a refused email recorded a hash")
	}
}

func TestVerifyEmailClaimless(t *testing.T) {
	vars, path := emailWorkspace(t, "postings", acmeSlug+"-follow-up",
		"Subject: Following up\n\nDear Hiring Manager,\n\nIs there any news?\n\nKind regards,\n")
	r := runCaddie(t, vars, "verify", path)
	if r.code != exitCheckFailed || !strings.Contains(r.stderr, "states no claims") {
		t.Errorf("exit %d: %s%s", r.code, r.stdout, r.stderr)
	}
}

// Salary figures trace to the posting's salary fields or a stored answer,
// and the posting's fields count in a negotiation email only.
func TestVerifyEmailSalary(t *testing.T) {
	const body = "The posting at Acme gives EUR 75,000 to 95,000.\n\nI have an offer of 99,000 from Globex.\n"
	offer := []document.Claim{{Line: 3, Kind: document.KindNumber, Text: "99,000"},
		{Line: 3, Kind: document.KindTerm, Text: "Globex"}}
	vars, path := emailWorkspace(t, "applied", acmeSlug+"-negotiation", body)
	out, r := verifyJSON(t, vars, path)
	if r.code != exitCheckFailed || !reflect.DeepEqual(out.Untraceable, offer) {
		t.Errorf("negotiation without answer: exit %d: %+v", r.code, out)
	}
	writeFile(t, filepath.Join(vars["CADDIE_WORKSPACE"], "answers.yml"),
		"company:\n  acme:\n    competing_offer: \"99,000 from Globex\"\n")
	if out, r = verifyJSON(t, vars, path); r.code != exitOK || !out.OK {
		t.Errorf("negotiation with answer: exit %d: %+v", r.code, out)
	}
	vars, path = emailWorkspace(t, "postings", acmeSlug+"-enquiry", body)
	out, r = verifyJSON(t, vars, path)
	want := append([]document.Claim{{Line: 1, Kind: document.KindTerm, Text: "EUR"},
		{Line: 1, Kind: document.KindNumber, Text: "75,000"},
		{Line: 1, Kind: document.KindNumber, Text: "95,000"}}, offer...)
	if r.code != exitCheckFailed || !reflect.DeepEqual(out.Untraceable, want) {
		t.Errorf("enquiry: exit %d: %+v", r.code, out)
	}
}
