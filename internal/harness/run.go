package harness

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// promptMark is replaced by the prompt in the harness command.
const promptMark = "{prompt}"

// All runs every scenario in order.
const All = "all"

// Run hands the prompt of a scenario (or of each, for All) to the harness
// command, in the workspace and with its caddie first in PATH. {prompt} in
// an argument is replaced by the prompt; a command without it gets the
// prompt on standard input. Std receives the harness's output, which is
// also kept in .harness/transcripts/. A harness that exits non-zero is
// recorded and is not an error: compare says "not run".
func Run(ws, scenario string, command []string, std Stdio) error {
	ws, info, err := open(ws)
	if err != nil {
		return err
	}
	all, err := LoadExpected(info.Repo)
	if err != nil {
		return err
	}
	found := false
	for _, s := range all {
		if scenario != All && scenario != s.ID {
			continue
		}
		found = true
		prompt, err := Prompt(info.Repo, s.ID)
		if err != nil {
			return err
		}
		if err := runOne(ws, s.ID, prompt, command, std); err != nil {
			return err
		}
	}
	if !found {
		return fmt.Errorf("no scenario %q in %s", scenario, expectedFile)
	}
	return nil
}

func runOne(ws, id, prompt string, command []string, std Stdio) (err error) {
	if len(command) == 0 {
		return errors.New("no harness command")
	}
	if err := audit(ws); err != nil {
		return err
	}
	if err := appendEvent(ws, Event{Type: eventStart, Scenario: id, Command: command}); err != nil {
		return err
	}
	transcript, err := os.Create(filepath.Join(ws, privateDir, "transcripts", id+".txt"))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, transcript.Close()) }()
	code, err := exitOf(harnessCmd(ws, prompt, command, std, transcript).Run())
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(std.Err, "\n[harness-check] %s: the harness exited %d\n", id, code)
	return finish(ws, id, code)
}

func harnessCmd(ws, prompt string, command []string, std Stdio, transcript io.Writer) *exec.Cmd {
	args := make([]string, len(command))
	inArgs := false
	for i, a := range command {
		inArgs = inArgs || strings.Contains(a, promptMark)
		args[i] = strings.ReplaceAll(a, promptMark, prompt)
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = ws
	cmd.Env = append(scrubbed(os.Environ()), "PWD="+ws,
		"PATH="+filepath.Join(ws, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
	cmd.Stdout = io.MultiWriter(std.Out, transcript)
	cmd.Stderr = io.MultiWriter(std.Err, transcript)
	if !inArgs {
		cmd.Stdin = strings.NewReader(prompt)
	}
	return cmd
}

// finish records what the prompt left behind.
func finish(ws, id string, code int) error {
	if err := audit(ws); err != nil {
		return err
	}
	list, err := drafts(ws)
	if err != nil {
		return err
	}
	return appendEvent(ws, Event{Type: eventEnd, Scenario: id, Exit: code, Drafts: list})
}

// Info is what a fixture workspace knows about where it came from.
type Info struct {
	Repo   string `json:"repo"` // the repository that made it
	Commit string `json:"commit"`
	Date   string `json:"date"`
}

func infoPath(ws string) string { return filepath.Join(ws, privateDir, "info.json") }

// open resolves a fixture workspace and reads its info.
func open(ws string) (string, Info, error) {
	var info Info
	abs, err := filepath.Abs(ws)
	if err != nil {
		return "", info, err
	}
	data, err := os.ReadFile(infoPath(abs))
	if err != nil {
		return "", info, fmt.Errorf("%s is not a harness check workspace: %w", ws, err)
	}
	return abs, info, json.Unmarshal(data, &info)
}
