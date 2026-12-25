package outcome

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/lamurian/caddie/internal/memory"
)

// File is the outcome log inside the state directory.
const File = "outcomes.jsonl"

// Stage is what happened to an application.
type Stage string

// The stages (ADR 0035).
const (
	Applied   Stage = "applied"
	Test      Stage = "test"
	Interview Stage = "interview"
	Offer     Stage = "offer"
	Accepted  Stage = "accepted"
	Rejected  Stage = "rejected"
	Withdrawn Stage = "withdrawn"
	NoReply   Stage = "no_reply"
)

// Stages lists every stage in the order the help text gives them.
var Stages = []Stage{Applied, Test, Interview, Offer, Accepted, Rejected, Withdrawn, NoReply}

func (s Stage) valid() bool { return slices.Contains(Stages, s) }

// final reports whether nothing may follow s.
func (s Stage) final() bool { return s == Accepted || s == Rejected || s == Withdrawn }

// ends reports whether there is nothing left to chase after s. no_reply
// ends the chase too, though a late answer can still be logged.
func (s Stage) ends() bool { return s.final() || s == NoReply }

// Entry is one line of outcomes.jsonl. NextRound and Acceptance are the
// bands shown when the user applied; they are empty on later stages.
type Entry struct {
	Slug       string `json:"slug"`
	Stage      Stage  `json:"stage"`
	At         string `json:"at"`
	NextRound  string `json:"next_round"`
	Acceptance string `json:"acceptance"`
	Note       string `json:"note"`
}

// Log is outcomes.jsonl as read: every usable entry in file order, which is
// the order things were logged, and a problem for every other line.
type Log struct {
	Entries  []Entry
	Problems []memory.Problem
}

// Path is the outcome log of the state directory.
func Path(stateDir string) string { return filepath.Join(stateDir, File) }

// ReadLog reads the log leniently (ADR 0007): a missing file is empty, and
// blank or malformed lines are reported and skipped.
func ReadLog(stateDir string) (Log, error) {
	l := Log{Entries: []Entry{}, Problems: []memory.Problem{}}
	data, err := os.ReadFile(Path(stateDir))
	if errors.Is(err, fs.ErrNotExist) {
		return l, nil
	}
	if err != nil {
		return l, err
	}
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for n := 1; sc.Scan(); n++ {
		e, problem := parseLine(sc.Text())
		if problem != "" {
			l.Problems = append(l.Problems, memory.Problem{File: Path(stateDir), Line: n, Message: problem})
			continue
		}
		l.Entries = append(l.Entries, e)
	}
	return l, sc.Err()
}

// parseLine returns the line's entry, or why it cannot be used.
func parseLine(line string) (Entry, string) {
	var e Entry
	if strings.TrimSpace(line) == "" {
		return e, "blank line, skipped"
	}
	if err := json.Unmarshal([]byte(line), &e); err != nil {
		return e, fmt.Sprintf("not a JSON object, skipped (%v)", err)
	}
	if e.Slug == "" {
		return e, "no slug, skipped"
	}
	if !e.Stage.valid() {
		return e, fmt.Sprintf("%s: unknown stage %q, skipped", e.Slug, e.Stage)
	}
	if _, err := time.Parse(time.DateOnly, e.At); err != nil {
		return e, fmt.Sprintf("%s: date %q is not YYYY-MM-DD, skipped", e.Slug, e.At)
	}
	return e, ""
}

// For returns the entries of one slug, in file order.
func (l Log) For(slug string) []Entry {
	out := []Entry{}
	for _, e := range l.Entries {
		if e.Slug == slug {
			out = append(out, e)
		}
	}
	return out
}

// Closed is every slug whose last logged outcome ends the process: what
// follow-ups stops asking about.
func (l Log) Closed() map[string]bool {
	out := map[string]bool{}
	for _, e := range l.Entries {
		out[e.Slug] = e.Stage.ends()
	}
	return out
}

// appendEntry adds e as one line. A file missing its final newline gets one
// first; a failed write is cut off again, so no half line stays behind.
func appendEntry(stateDir string, e Entry) (err error) {
	var line bytes.Buffer
	enc := json.NewEncoder(&line)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(e); err != nil {
		return err
	}
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(Path(stateDir), os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	data := line.Bytes()
	if last := make([]byte, 1); fi.Size() > 0 {
		if _, err := f.ReadAt(last, fi.Size()-1); err != nil {
			return err
		}
		if last[0] != '\n' {
			data = append([]byte("\n"), data...)
		}
	}
	if _, err := f.Write(data); err != nil {
		return errors.Join(err, f.Truncate(fi.Size()))
	}
	return nil
}
