// Command harnesscheck runs the harness check of PRD §13
// (docs/harness-check/README.md). It is a development tool, not part of
// Caddie.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/lamurian/caddie/internal/harness"
)

const usage = `Usage, from the repository root:
  harnesscheck new <dir>              make a fixture workspace
  harnesscheck run <workspace> <scenario|all> -- <harness command...>
                                      send the fixed prompts to a harness
  harnesscheck compare <workspace>... compare finished runs
  harnesscheck shim <workspace> ...   what bin/caddie runs
`

var errUsage = errors.New("usage")

func main() {
	os.Exit(run(os.Args[1:], harness.Stdio{In: os.Stdin, Out: os.Stdout, Err: os.Stderr}))
}

// run exits 0 on success, 1 when a comparison does not pass, 2 on a bad
// command line and 9 on any other error. shim exits as caddie did.
func run(args []string, std harness.Stdio) int {
	code, err := dispatch(args, std)
	switch {
	case errors.Is(err, errUsage):
		_, _ = io.WriteString(std.Err, usage)
		return 2
	case err != nil:
		_, _ = fmt.Fprintf(std.Err, "harnesscheck: %v\n", err)
		return 9
	}
	return code
}

func dispatch(args []string, std harness.Stdio) (int, error) {
	if len(args) < 2 {
		return 0, errUsage
	}
	name, rest := args[0], args[1:]
	switch {
	case name == "new" && len(rest) == 1:
		return 0, newWorkspace(rest[0], std)
	case name == "run" && len(rest) > 3 && rest[2] == "--":
		return 0, harness.Run(rest[0], rest[1], rest[3:], std)
	case name == "compare":
		return compare(rest, std)
	case name == "shim":
		return harness.Shim(rest[0], rest[1:], std)
	}
	return 0, errUsage
}

func newWorkspace(dir string, std harness.Stdio) error {
	if err := harness.New(".", dir, nil); err != nil {
		return err
	}
	_, err := fmt.Fprintf(std.Out, "workspace ready: %s\n", dir)
	return err
}

func compare(workspaces []string, std harness.Stdio) (int, error) {
	scenarios, err := harness.LoadExpected(".")
	if err != nil {
		return 0, err
	}
	report, pass, err := harness.Compare(scenarios, workspaces)
	if err != nil {
		return 0, err
	}
	if _, err := io.WriteString(std.Out, report); err != nil {
		return 0, err
	}
	if !pass {
		return 1, nil
	}
	return 0, nil
}
