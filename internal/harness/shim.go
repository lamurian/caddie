package harness

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// maxKept is how much of a command's output the log holds.
const maxKept = 1 << 20

// Stdio is the input and output a command is run with.
type Stdio struct {
	In       io.Reader
	Out, Err io.Writer
}

// Shim runs the workspace's caddie binary with args, as bin/caddie does,
// and logs the call. The arguments, input, output and exit code pass
// through unchanged. An error means the call could not be run or logged.
func Shim(ws string, args []string, std Stdio) (code int, err error) {
	unlock, err := lock(ws)
	if err != nil {
		return 0, err
	}
	defer func() { err = errors.Join(err, unlock()) }()
	if err := audit(ws); err != nil {
		return 0, err
	}
	var out, stderr bytes.Buffer
	cmd := exec.Command(filepath.Join(ws, privateDir, "caddie"), args...)
	cmd.Stdin = std.In
	cmd.Stdout = io.MultiWriter(std.Out, &out)
	cmd.Stderr = io.MultiWriter(std.Err, &stderr)
	cmd.Env = append(scrubbed(os.Environ()), "CADDIE_WORKSPACE="+ws)
	code, err = exitOf(cmd.Run())
	if err != nil {
		return 0, err
	}
	if err := appendEvent(ws, Event{Type: eventCall, Args: args, Exit: code,
		Out: kept(out.String()), Err: kept(stderr.String())}); err != nil {
		return code, err
	}
	return code, remember(ws)
}

// lock makes parallel calls take turns, so that the files one call writes
// are not read as another's edit.
func lock(ws string) (func() error, error) {
	f, err := os.OpenFile(filepath.Join(ws, privateDir, "lock"), os.O_WRONLY|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return nil, errors.Join(err, f.Close())
	}
	return f.Close, nil
}

// scrubbed drops the caller's CADDIE_* settings: a run must never read or
// write the user's own workspace.
func scrubbed(env []string) []string {
	out := make([]string, 0, len(env))
	for _, v := range env {
		if !strings.HasPrefix(v, "CADDIE_") {
			out = append(out, v)
		}
	}
	return out
}

// exitOf is the exit code of a finished command; a command that could not
// start is an error.
func exitOf(err error) (int, error) {
	var exit *exec.ExitError
	switch {
	case err == nil:
		return 0, nil
	case errors.As(err, &exit):
		return exit.ExitCode(), nil
	}
	return 0, err
}

func kept(s string) string { return s[:min(len(s), maxKept)] }
