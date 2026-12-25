package finding

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

type parser struct {
	path  string
	file  File
	kind  Kind
	item  *Item
	start int // line of the item being read
}

func (p *parser) fail(line int, format string, args ...any) error {
	return fmt.Errorf("%w: %s:%d: %s", ErrMalformed, p.path, line, fmt.Sprintf(format, args...))
}

// parse reads the whole file. Anything it does not understand is an error,
// because the next write would drop it.
func parse(path, data string) (File, error) {
	p := &parser{path: path, file: emptyFile()}
	lines := strings.Split(strings.ReplaceAll(data, "\r\n", "\n"), "\n")
	end, err := p.frontmatter(lines)
	if err != nil {
		return File{}, err
	}
	for i := end + 1; i < len(lines); i++ {
		if err := p.line(i+1, strings.TrimRight(lines[i], " \t")); err != nil {
			return File{}, err
		}
	}
	return p.file, p.finish()
}

// frontmatter reads the "---" block and returns the index of its last line.
func (p *parser) frontmatter(lines []string) (int, error) {
	if lines[0] != "---" {
		return 0, p.fail(1, "want a --- frontmatter block")
	}
	end := slices.Index(lines[1:], "---") + 1
	if end == 0 {
		return 0, p.fail(1, "the frontmatter is not closed with ---")
	}
	var head struct {
		Company string `yaml:"company"`
		Updated string `yaml:"updated"`
	}
	dec := yaml.NewDecoder(bytes.NewReader([]byte(strings.Join(lines[1:end], "\n"))))
	dec.KnownFields(true)
	if err := dec.Decode(&head); err != nil || head.Company == "" {
		return 0, p.fail(2, "frontmatter needs company and updated only")
	}
	p.file.Company, p.file.Updated = head.Company, head.Updated
	return end, nil
}

func (p *parser) line(n int, s string) error {
	switch {
	case s == "":
		return nil
	case strings.HasPrefix(s, "## "):
		return p.section(n, s[3:])
	case strings.HasPrefix(s, "- "):
		if err := p.finish(); err != nil {
			return err
		}
		if p.kind == "" {
			return p.fail(n, "a finding before the first ## section")
		}
		p.item, p.start = &Item{Fact: s[2:]}, n
		return nil
	case strings.HasPrefix(s, "  - ") && p.item != nil:
		return p.field(n, s[4:])
	}
	return p.fail(n, "unexpected line")
}

func (p *parser) section(n int, title string) error {
	if err := p.finish(); err != nil {
		return err
	}
	kind, ok := ParseKind(strings.ToLower(title))
	if !ok {
		return p.fail(n, "unknown section %q", title)
	}
	p.kind = kind
	return nil
}

func (p *parser) field(n int, s string) error {
	key, val, _ := strings.Cut(s, ": ")
	switch key {
	case "source":
		p.item.Source = val
	case "quote":
		if len(val) < 2 || val[0] != '"' || val[len(val)-1] != '"' {
			return p.fail(n, `quote must be wrapped in "…"`)
		}
		p.item.Quote = val[1 : len(val)-1]
	case "dated":
		return p.dates(n, s)
	default:
		return p.fail(n, "unknown key %q", key)
	}
	return nil
}

// dates reads "dated: D · checked: D · status: S".
func (p *parser) dates(n int, s string) error {
	vals := map[string]string{}
	for _, part := range strings.Split(s, " · ") {
		key, val, _ := strings.Cut(part, ": ")
		vals[key] = val
	}
	for _, key := range []string{"dated", "checked"} {
		if _, err := time.Parse(time.DateOnly, vals[key]); err != nil {
			return p.fail(n, "%s: want YYYY-MM-DD", key)
		}
	}
	status := Status(vals["status"])
	if status != Checked && status != Unchecked && status != Stale {
		return p.fail(n, "status: want checked, unchecked or stale")
	}
	p.item.Dated, p.item.Checked, p.item.stored = vals["dated"], vals["checked"], status
	return nil
}

// finish adds the item being read, which must be complete.
func (p *parser) finish() error {
	i := p.item
	if i == nil {
		return nil
	}
	p.item = nil
	if i.Fact == "" || i.Source == "" || i.Quote == "" || i.stored == "" {
		return p.fail(p.start, "a finding needs a fact, source, quote and dated line")
	}
	p.file.Items[p.kind] = append(p.file.Items[p.kind], *i)
	return nil
}
