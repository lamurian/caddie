package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/config"
)

// runInit runs caddie in an empty workspace root with stdin; .env and
// .env.example live in root too.
func runInit(t *testing.T, root, stdin string, args ...string) result {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(args, env{
		stdin: strings.NewReader(stdin), stdout: &out, stderr: &errOut,
		lookup: func(k string) (string, bool) { return root, k == "CADDIE_WORKSPACE" },
		dotenv: filepath.Join(root, ".env"),
	})
	return result{code, out.String(), errOut.String()}
}

func initRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	copyFile(t, "../../.env.example", filepath.Join(root, ".env.example"))
	for _, p := range []string{"who", "un"} {
		copyFile(t, "../../portals/"+p+".yml", filepath.Join(root, "portals", p+".yml"))
	}
	return root
}

// aboutLines answers the questions about the user, which come first.
const aboutLines = "Mira Example\n\n\n\n\n\nA biostatistician.\n"

const aboutJSON = `"about.name": "Mira Example", "about.summary": "A biostatistician."`

func TestInitInteractive(t *testing.T) {
	root := initRoot(t)
	r := runInit(t, root, aboutLines+"me@example.org\n\nintern\n", "init")
	if r.code != exitOK {
		t.Fatalf("exit %d: %s%s", r.code, r.stdout, r.stderr)
	}
	for _, want := range []string{"created " + filepath.Join(root, ".env"), "ok   about: about.md", "ok   preferences: preferences.yml",
		"ok   answers: answers.yml", "Organisation portals to search (un, who) [un, who]"} {
		if !strings.Contains(r.stdout, want) {
			t.Errorf("stdout lacks %q:\n%s", want, r.stdout)
		}
	}
	p, err := config.LoadPreferences(filepath.Join(root, "preferences.yml"))
	if err != nil || p.Contact.Email != "me@example.org" || p.Roles.Exclude[0] != "intern" {
		t.Errorf("preferences: %+v, %v", p, err)
	}
	if r := runInit(t, root, "", "validate"); r.code != exitOK || strings.Count(r.stdout, "ok ") != 3 {
		t.Errorf("validate: exit %d: %s%s", r.code, r.stdout, r.stderr)
	}
	// A second run changes nothing and asks nothing.
	if r := runInit(t, root, "", "init"); r.code != exitOK || strings.Contains(r.stdout, "Answer each") {
		t.Errorf("rerun: exit %d: %s%s", r.code, r.stdout, r.stderr)
	}
}

func TestInitQuestionsAndAnswers(t *testing.T) {
	root := initRoot(t)
	r := runInit(t, root, "", "init", "--questions")
	var q questionsOutput
	if err := json.Unmarshal([]byte(r.stdout), &q); err != nil || r.code != exitOK || len(q.Missing) != 3 || len(q.Questions) < 20 {
		t.Fatalf("questions: exit %d, %v: %s", r.code, err, r.stdout)
	}
	if _, err := os.Stat(filepath.Join(root, ".env")); err == nil {
		t.Error("--questions wrote .env")
	}
	r = runInit(t, root, `{`+aboutJSON+`, "roles.exclude": ["intern"], "role.exclude": "x"}`, "init", "--answers", "-")
	if r.code != exitUsage || !strings.Contains(r.stderr, `unknown question id "role.exclude"`) {
		t.Errorf("typo: exit %d: %s", r.code, r.stderr)
	}
	answers := `{` + aboutJSON + `, "roles.exclude": ["intern"], "global.notice_period": "1 month",
		"visa.sponsorship": "required", "family.needs": ["partner can work"]}`
	r = runInit(t, root, answers, "init", "--answers", "-")
	if r.code != exitOK {
		t.Fatalf("answers: exit %d: %s%s", r.code, r.stdout, r.stderr)
	}
	p, err := config.LoadPreferences(filepath.Join(root, "preferences.yml"))
	if err != nil || p.Visa.Sponsorship != "required" || len(p.Family.Needs) != 1 {
		t.Errorf("preferences: %+v, %v", p, err)
	}
	data, _ := os.ReadFile(filepath.Join(root, "answers.yml"))
	if !strings.Contains(string(data), "notice_period: 1 month") {
		t.Errorf("answers.yml:\n%s", data)
	}
	r = runInit(t, root, "", "init", "--questions")
	if !strings.Contains(r.stdout, `"missing": []`) || !strings.Contains(r.stdout, `"questions": []`) {
		t.Errorf("nothing missing: %s", r.stdout)
	}
}

// A reply that does not fit, with no more input, cannot be re-asked.
func TestInitBadAnswerAtEOF(t *testing.T) {
	r := runInit(t, initRoot(t), aboutLines+"\n\n\n\nweekly", "init")
	if r.code != exitUsage || !strings.Contains(r.stderr, "salary.period") {
		t.Errorf("exit %d: %s", r.code, r.stderr)
	}
}

// Nobody answering is an error, not a silent set of defaults. Only the
// name and summary have no default.
func TestInitWithoutAnswers(t *testing.T) {
	for name, args := range map[string][]string{
		"terminal": {"init"}, "answers": {"init", "--answers", "-"},
	} {
		root := initRoot(t)
		r := runInit(t, root, "", args...)
		if r.code != exitUsage || !strings.Contains(r.stderr, "caddie init: usage error") {
			t.Errorf("%s: exit %d: %s", name, r.code, r.stderr)
		}
		for _, f := range []string{"history/about.md", "preferences.yml", "answers.yml"} {
			if _, err := os.Stat(filepath.Join(root, f)); err == nil {
				t.Errorf("%s: %s written", name, f)
			}
		}
	}
	if r := runInit(t, initRoot(t), "{}", "init", "--answers", "-"); r.code != exitUsage || !strings.Contains(r.stderr, "about.name") {
		t.Errorf("no name: exit %d: %s", r.code, r.stderr)
	}
	if r := runInit(t, initRoot(t), "{"+aboutJSON+"}", "init", "--answers", "-"); r.code != exitOK {
		t.Errorf("name and summary only: exit %d: %s", r.code, r.stderr)
	}
}

// A fresh clone with only about.md missing fails validate, and init then
// asks only about the user and leaves the other files alone.
func TestAboutMissing(t *testing.T) {
	root := initRoot(t)
	if r := runInit(t, root, "{"+aboutJSON+"}", "init", "--answers", "-"); r.code != exitOK {
		t.Fatalf("init: %s", r.stderr)
	}
	if err := os.Remove(filepath.Join(root, "history", "about.md")); err != nil {
		t.Fatal(err)
	}
	if r := runInit(t, root, "", "validate"); r.code != exitConfig || !strings.Contains(r.stdout, "fail about: about.md") {
		t.Errorf("validate: exit %d: %s", r.code, r.stdout)
	}
	r := runInit(t, root, "", "init", "--questions")
	if !strings.Contains(r.stdout, `"about.name"`) || strings.Contains(r.stdout, `"contact.email"`) {
		t.Errorf("questions: %s", r.stdout)
	}
	if r := runInit(t, root, "{"+aboutJSON+"}", "init", "--answers", "-"); r.code != exitOK {
		t.Errorf("second init: exit %d: %s", r.code, r.stderr)
	}
}

func TestValidate(t *testing.T) {
	root := initRoot(t)
	r := runInit(t, root, "", "validate")
	if r.code != exitConfig || !strings.Contains(r.stdout, "fail preferences") || !strings.Contains(r.stderr, "run caddie init") {
		t.Errorf("missing: exit %d: %s%s", r.code, r.stdout, r.stderr)
	}
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("answers.yml", "global: [x]\n")
	if r := runInit(t, root, "", "validate", "answers"); r.code != exitMalformed {
		t.Errorf("malformed answers: exit %d: %s", r.code, r.stderr)
	}
	for content, want := range map[string]string{
		"apply:\n  require_gat: true\n": "require_gat",
		"visa: {sponsorship: maybe}\n":  "visa.sponsorship",
		"rankings: {top_n: 3}\n":        "rankings",
		"work_mode: [office]\n":         "work_mode",
		"salary:\n  minimum: -1\n":      "must not be negative",
	} {
		write("preferences.yml", content)
		if r := runInit(t, root, "", "validate", "preferences"); r.code != exitConfig || !strings.Contains(r.stderr, want) {
			t.Errorf("%q: exit %d: %s", content, r.code, r.stderr)
		}
	}
	write("preferences.yml", "ranking: {top_n: 3}\nroles: {include: [analyst]}\napply:\n  require_gate: false\n")
	r = runInit(t, root, "", "validate", "preferences")
	want := "ok   preferences: preferences.yml\n" +
		"note preferences: ranking no longer does anything and can be deleted\n" +
		"note preferences: roles.include no longer does anything and can be deleted\n" +
		"note preferences: apply.require_gate no longer does anything and can be deleted\n"
	if r.code != exitOK || r.stdout != want {
		t.Errorf("removed keys: exit %d: %q %s", r.code, r.stdout, r.stderr)
	}
	if r := runInit(t, root, "", "validate", "history"); r.code != exitUsage {
		t.Errorf("unknown file: exit %d", r.code)
	}
}
