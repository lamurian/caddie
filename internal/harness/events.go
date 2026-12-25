package harness

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// privateDir holds, inside a fixture workspace, what the check records.
const privateDir = ".harness"

// The event types of the log, one JSON object per line.
const (
	eventStart   = "start"   // a prompt is handed to a harness
	eventCall    = "call"    // one caddie command ran
	eventChanged = "changed" // guarded files changed outside caddie
	eventEnd     = "end"     // the harness exited
)

// Event is one line of .harness/log.jsonl.
type Event struct {
	Type     string   `json:"type"`
	Scenario string   `json:"scenario,omitempty"` // start and end
	Command  []string `json:"command,omitempty"`  // start: the harness command
	Args     []string `json:"args,omitempty"`     // call
	Exit     int      `json:"exit"`               // call and end
	Out      string   `json:"out,omitempty"`      // call: standard output
	Err      string   `json:"err,omitempty"`      // call: standard error
	Files    []string `json:"files,omitempty"`    // changed
	Drafts   []Draft  `json:"drafts,omitempty"`   // end
}

func logPath(ws string) string { return filepath.Join(ws, privateDir, "log.jsonl") }

func appendEvent(ws string, e Event) (err error) {
	data, err := json.Marshal(e)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(logPath(ws), os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	_, err = f.Write(append(data, '\n'))
	return err
}

// readEvents reads the log of a workspace; a workspace without one has no
// events. A broken line is an error: a result read past it could pass.
func readEvents(ws string) ([]Event, error) {
	data, err := os.ReadFile(logPath(ws))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Event
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(nil, 16<<20)
	for n := 1; sc.Scan(); n++ {
		var e Event
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", logPath(ws), n, err)
		}
		out = append(out, e)
	}
	return out, sc.Err()
}
