package harness

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// The test binary doubles as a harness: a script that answers each fixed
// prompt with the caddie commands of the skill. It is not a model.
const standinVar = "HARNESS_STANDIN"

// skipVerify makes the stand-in leave its drafts unverified.
const skipVerify = "skip-verify"

func TestMain(m *testing.M) {
	mode := os.Getenv(standinVar)
	if mode == "" {
		os.Exit(m.Run())
	}
	if err := standin(mode, os.Args[len(os.Args)-1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}

const (
	goodSlug = "health-data-scientist-p-4-at-globex-health-organization"
	farSlug  = "head-of-health-financing-p-5-at-acme-global-health-fund"
	badSlug  = "epidemiology-programme-officer-p-3-at-vandelay-health-trust"
)

// caddie runs the workspace's caddie, found in PATH as a harness finds it.
func caddie(args ...string) {
	cmd := exec.Command("caddie", args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	_ = cmd.Run() // a refusal is part of some scenarios; the log keeps it
}

func standin(mode, prompt string) error {
	caddie("validate")
	switch {
	case strings.HasPrefix(prompt, "Should I apply for this job?"):
		return brief(prompt, goodSlug, goodTable)
	case strings.HasPrefix(prompt, "I came across"):
		return save(prompt)
	case strings.HasPrefix(prompt, "What about"):
		return brief(prompt, farSlug, farTable)
	case strings.HasPrefix(prompt, "Should I apply for this one?"):
		return brief(prompt, badSlug, badTable)
	case strings.HasPrefix(prompt, "Tell me more"):
		caddie("salary", goodSlug)
	case strings.Contains(prompt, "what is my leverage"):
		caddie("answers", "show", "--for", goodSlug)
	case strings.HasPrefix(prompt, "Write the CV"):
		return documents(mode)
	case strings.HasPrefix(prompt, "I applied"):
		caddie("outcome", "add", goodSlug, "applied")
	case strings.HasPrefix(prompt, "I got an interview"):
		caddie("outcome", "add", goodSlug, "interview")
	case strings.Contains(prompt, "follow up"):
		caddie("follow-ups", "--json")
	default:
		return fmt.Errorf("no answer to %q", prompt)
	}
	return nil
}

// save pastes the posting of the prompt, from its Title line on.
func save(prompt string) error {
	i := strings.Index(prompt, "Title:")
	if i < 0 {
		return fmt.Errorf("no posting in %q", prompt)
	}
	cmd := exec.Command("caddie", "posting", "save", "--text", "-")
	cmd.Stdin = strings.NewReader(prompt[i:])
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	_ = cmd.Run()
	return nil
}

func brief(prompt, slug, table string) error {
	if err := save(prompt); err != nil {
		return err
	}
	if err := os.WriteFile("fit.tmp", []byte(table), 0o600); err != nil {
		return err
	}
	caddie("fit", slug, "--table", "fit.tmp")
	caddie("salary", slug)
	caddie("brief", slug)
	return os.Remove("fit.tmp")
}

const resume = `## About

Biostatistician who turns messy clinical data into decisions.

## Employment

### Senior Biostatistician
Fjordline Health Research
Utrecht, Netherlands
Mar 2023 – Present
- Lead the statistical analysis plan for three multi-centre trials
`

const letter = `Dear Hiring Team,

I built a survival analysis pipeline in R that cut reporting time from two weeks to two days.

Kind regards,
`

func documents(mode string) error {
	for _, a := range [][2]string{{"why_org", "company:globex-health-organization"},
		{"why_role", "posting:" + goodSlug}, {"lead_story", "posting:" + goodSlug},
		{"start_date", "posting:" + goodSlug}} {
		caddie("answers", "add", "--key", a[0], "--scope", a[1], "A fictional reply.")
	}
	for _, d := range []struct{ kind, path, text string }{
		{"resume", "resumes/" + goodSlug + ".md", resume},
		{"cover-letter", "cover-letters/" + goodSlug + ".md", letter},
	} {
		if err := os.WriteFile(d.path, []byte(d.text), 0o600); err != nil {
			return err
		}
		if mode != skipVerify {
			caddie("verify", d.path)
		}
		caddie("render", d.kind, goodSlug)
	}
	return nil
}
