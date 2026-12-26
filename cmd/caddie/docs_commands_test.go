package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/lamurian/caddie/internal/document"
	"github.com/lamurian/caddie/internal/finding"
	"github.com/lamurian/caddie/internal/outcome"
)

const skillDir = "../../.agents/skills/caddie/"

// userDocs are the documents whose `caddie …` commands a reader may copy.
func userDocs(t *testing.T) []string {
	t.Helper()
	refs, err := filepath.Glob(skillDir + "references/*.md")
	if err != nil || len(refs) == 0 {
		t.Fatalf("no skill references: %v", err)
	}
	return append(refs, skillDir+"SKILL.md", "../../README.md", "../../AGENTS.md")
}

var codeSpan = regexp.MustCompile("`([^`]+)`")

// shownCommands are the `caddie …` commands of a Markdown text: lines of
// fenced blocks, with `\` continuations joined, and inline code.
func shownCommands(text string) []string {
	var out []string
	var prose strings.Builder
	fenced := false
	for _, line := range strings.Split(strings.ReplaceAll(text, "\\\n", " "), "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "```"):
			fenced = !fenced
		case fenced:
			out = append(out, strings.TrimPrefix(trimmed, "$ "))
		default:
			prose.WriteString(line + " ")
		}
	}
	for _, m := range codeSpan.FindAllStringSubmatch(prose.String(), -1) {
		out = append(out, m[1])
	}
	return slices.DeleteFunc(out, func(c string) bool { return !strings.HasPrefix(c, "caddie ") })
}

var shellWord = regexp.MustCompile(`"[^"]*"|'[^']*'|\S+`)

// words splits a command line, stopping where the shell takes over.
func words(command string) []string {
	all := shellWord.FindAllString(command, -1)
	for i, w := range all {
		if slices.Contains([]string{"|", "||", "&&", ";", ">", "<", "#"}, w) || strings.HasPrefix(w, "<<") {
			return all[:i]
		}
	}
	return all
}

func placeholder(w string) bool {
	return strings.HasPrefix(w, "<") || strings.HasPrefix(w, "…") || strings.HasPrefix(w, `"`)
}

var printedFlag = regexp.MustCompile(`(?m)^  -([a-z0-9-]+)`)

// helpFlags asks the CLI itself: the flags `-h` prints, and whether the
// command line before it exists.
func helpFlags(t *testing.T, args ...string) (flags []string, ok bool) {
	t.Helper()
	r := runInit(t, t.TempDir(), "", append(args, "-h")...)
	for _, m := range printedFlag.FindAllStringSubmatch(r.stderr, -1) {
		flags = append(flags, m[1])
	}
	return flags, r.code == exitOK
}

// commandFlags checks the command and subcommand of w and returns the flags
// they take.
func commandFlags(t *testing.T, w []string) ([]string, error) {
	t.Helper()
	name := w[1]
	if _, known := commands[name]; !known {
		return nil, fmt.Errorf("no command %q", name)
	}
	flags, plain := helpFlags(t, name)
	if plain || len(w) < 3 {
		return flags, nil
	}
	for _, sub := range strings.Split(w[2], "|") {
		f, ok := helpFlags(t, name, sub)
		if !ok {
			return nil, fmt.Errorf("no subcommand %q of %q", sub, name)
		}
		flags = append(flags, f...)
	}
	return flags, nil
}

// checkCommand says what is wrong with a documented command, or nil.
func checkCommand(t *testing.T, command string) error {
	t.Helper()
	w := words(command)
	if len(w) < 2 || w[1] == "help" || placeholder(w[1]) {
		return nil
	}
	flags, err := commandFlags(t, w)
	if err != nil {
		return err
	}
	for i, word := range w[2:] {
		word = strings.Trim(word, "[]")
		if !strings.HasPrefix(word, "-") || word == "-" {
			continue
		}
		for _, f := range strings.Split(word, "|") {
			if !slices.Contains(flags, strings.TrimLeft(f, "-")) {
				return fmt.Errorf("no flag %q", f)
			}
		}
		if err := checkKind(word, w[2:], i); err != nil {
			return err
		}
	}
	return checkArgument(w)
}

// checkKind checks the value of `finding add --kind`.
func checkKind(flag string, w []string, i int) error {
	if flag != "--kind" || i+1 >= len(w) || placeholder(w[i+1]) {
		return nil
	}
	if _, ok := finding.ParseKind(w[i+1]); !ok {
		return fmt.Errorf("no finding kind %q", w[i+1])
	}
	return nil
}

// checkArgument checks the fixed words some commands take as arguments.
func checkArgument(w []string) error {
	switch {
	case w[1] == "render" && len(w) > 2 && !placeholder(w[2]):
		for _, kind := range strings.Split(w[2], "|") {
			if _, err := document.ParseKind(kind); err != nil {
				return err
			}
		}
	case w[1] == "outcome" && len(w) > 4 && w[2] == "add" && !placeholder(w[4]):
		if !slices.Contains(outcome.Stages, outcome.Stage(w[4])) {
			return fmt.Errorf("no outcome stage %q", w[4])
		}
	}
	return nil
}

// Every command the skill, the README and AGENTS.md show must exist in the
// CLI with that syntax, so that the docs cannot drift from it.
func TestDocumentedCommandsExist(t *testing.T) {
	total := 0
	for _, path := range userDocs(t) {
		for _, command := range shownCommands(readFile(t, path)) {
			total++
			if err := checkCommand(t, command); err != nil {
				t.Errorf("%s: `%s`: %v", path, command, err)
			}
		}
	}
	if total < 50 {
		t.Errorf("only %d commands found: the extraction is broken", total)
	}
}

func TestDocumentedCommandCheck(t *testing.T) {
	doc := "Run `caddie serch x`.\n```sh\ncaddie posting sav <url>\ncaddie profile \\\n  --with-famly\n```\n" +
		"`caddie render letter <slug>` `caddie outcome add <slug> hired`\n" +
		"`caddie finding add <company> --kind gossip` `caddie seen add <id> --shown|--hidden`\n"
	found := shownCommands(doc)
	if len(found) != 7 {
		t.Fatalf("found %q", found)
	}
	for _, command := range found {
		if checkCommand(t, command) == nil {
			t.Errorf("`%s` passed", command)
		}
	}
	for _, command := range []string{
		"caddie posting save --text - <<'EOF'", "caddie seen add <id…> --shown|--rejected",
		"caddie answers add|show|list", "caddie profile [--json] [--with-contact]", "caddie <command>: <message>",
	} {
		if err := checkCommand(t, command); err != nil {
			t.Errorf("`%s`: %v", command, err)
		}
	}
}
