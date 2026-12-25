package fit

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

var (
	levels      = []string{LevelMust, LevelDesirable}
	reqStatuses = []string{StatusMet, StatusPartial, StatusMissing, StatusUnknown}
	kinds       = []string{KindVisa, KindFamily, KindCareer}
	importances = []string{ImportanceRequired, ImportanceHelpful}
	needStatus  = []string{StatusMet, StatusMissing, StatusUnknown}
)

// Parse reads a fit table strictly: unknown keys, bad enum values, a second
// document, or a table without a `must` requirement are ErrMalformed. name
// is used in error messages.
func Parse(name string, data []byte) (Table, error) {
	var t Table
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&t); err != nil && !errors.Is(err, io.EOF) {
		return t, fmt.Errorf("%w: %s: %s", ErrMalformed, name, oneLine(err))
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return t, fmt.Errorf("%w: %s: only one YAML document is allowed", ErrMalformed, name)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return t, fmt.Errorf("%w: %s: %s", ErrMalformed, name, oneLine(err))
	}
	return t, check{name: name, doc: &doc}.table(t)
}

func oneLine(err error) string { return strings.Join(strings.Fields(err.Error()), " ") }

// check validates a decoded table; doc supplies the line numbers.
type check struct {
	name string
	doc  *yaml.Node
}

func (c check) table(t Table) error {
	if len(t.Requirements) == 0 {
		return c.errAt(line(c.root(), "requirements"), "the requirement list is empty")
	}
	musts := 0
	for i, r := range t.Requirements {
		if err := c.requirement(c.item("requirements", i), r); err != nil {
			return err
		}
		if r.Level == LevelMust {
			musts++
		}
	}
	for i, n := range t.Needs {
		if err := c.need(c.item("needs", i), n); err != nil {
			return err
		}
	}
	if musts == 0 {
		return c.errAt(line(c.root(), "requirements"),
			"no requirement has level: must, so no band can be computed")
	}
	return nil
}

func (c check) requirement(n *yaml.Node, r *Requirement) error {
	if r == nil {
		return c.errAt(n.Line, "empty requirement")
	}
	if strings.TrimSpace(r.Text) == "" {
		return c.errAt(line(n, "text"), "requirement needs a text")
	}
	if err := c.enum(n, "level", r.Level, levels); err != nil {
		return err
	}
	return c.enum(n, "status", r.Status, reqStatuses)
}

func (c check) need(n *yaml.Node, need *Need) error {
	if need == nil {
		return c.errAt(n.Line, "empty need")
	}
	if strings.TrimSpace(need.Need) == "" {
		return c.errAt(line(n, "need"), "a need needs a need: description")
	}
	if err := c.enum(n, "kind", need.Kind, kinds); err != nil {
		return err
	}
	if err := c.enum(n, "importance", need.Importance, importances); err != nil {
		return err
	}
	return c.enum(n, "status", need.Status, needStatus)
}

func (c check) enum(n *yaml.Node, key, value string, allowed []string) error {
	if slices.Contains(allowed, value) {
		return nil
	}
	return c.errAt(line(n, key), "%s %q: want %s", key, value, strings.Join(allowed, ", "))
}

func (c check) errAt(n int, format string, args ...any) error {
	return fmt.Errorf("%w: %s:%d: %s", ErrMalformed, c.name, n, fmt.Sprintf(format, args...))
}

// root is the top-level mapping; an empty document gives an empty node.
func (c check) root() *yaml.Node {
	if len(c.doc.Content) == 0 {
		return &yaml.Node{Line: 1}
	}
	return c.doc.Content[0]
}

// item is the i-th entry of the list under key, or the root when the list
// is not written out there (an alias, say).
func (c check) item(key string, i int) *yaml.Node {
	list := value(c.root(), key)
	if list == nil || i >= len(list.Content) {
		return c.root()
	}
	return list.Content[i]
}

// value is the node under key in mapping m, or nil.
func value(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

// line is where key's value is written, else where m starts.
func line(m *yaml.Node, key string) int {
	if v := value(m, key); v != nil {
		return v.Line
	}
	return m.Line
}
