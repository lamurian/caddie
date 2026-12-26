package scales

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"go.yaml.in/yaml/v3"

	"github.com/lamurian/caddie/internal/salary"
)

const header = "# Downloaded by `caddie scales fetch` from the organisation's own documents,\n" +
	"# for your personal use. Do not publish or redistribute it (ADR 0043).\n"

// write puts the files of one scale in place, after package salary has
// accepted them as a whole. On an error an earlier file stays.
func (s Set) write(out output) error {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(s.Dir, ".new-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(stage) }()
	files := map[string]any{out.scale.ID + ".yml": out.scale}
	for name, table := range out.tables {
		files[name] = table
	}
	for name, v := range files {
		data, err := encode(v)
		if err != nil {
			return fmt.Errorf("write %s: %w", name, err)
		}
		if err := os.WriteFile(filepath.Join(stage, name), data, 0o600); err != nil {
			return err
		}
	}
	if _, err := salary.Load(stage, out.scale.ID); err != nil {
		return fmt.Errorf("the figures read do not make a valid scale: %w", err)
	}
	for name := range files {
		if err := os.Rename(filepath.Join(stage, name), filepath.Join(s.Dir, name)); err != nil {
			return err
		}
	}
	return nil
}

// encode writes YAML with plain numbers and each list on one line.
func encode(v any) ([]byte, error) {
	var node yaml.Node
	if err := node.Encode(v); err != nil {
		return nil, err
	}
	plain(&node)
	var b bytes.Buffer
	b.WriteString(header)
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(&node); err != nil {
		return nil, err
	}
	err := enc.Close()
	return b.Bytes(), err
}

func plain(n *yaml.Node) {
	if n.Kind == yaml.SequenceNode {
		n.Style = yaml.FlowStyle
	}
	if n.Kind == yaml.ScalarNode && n.Tag == "!!float" {
		if f, err := strconv.ParseFloat(n.Value, 64); err == nil {
			n.Value, n.Tag = strconv.FormatFloat(f, 'f', -1, 64), ""
		}
	}
	for _, c := range n.Content {
		plain(c)
	}
}
