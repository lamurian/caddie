package finding

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"
)

// markdown renders the file as PRD §12.9 shows it, every section present.
func (f File) markdown() ([]byte, error) {
	company, err := yaml.Marshal(f.Company)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "---\ncompany: %supdated: %s\n---\n", company, f.Updated)
	for _, k := range Kinds {
		fmt.Fprintf(&b, "## %s%s\n", strings.ToUpper(string(k[:1])), k[1:])
		for _, i := range f.Items[k] {
			fmt.Fprintf(&b, "- %s\n  - source: %s\n  - quote: \"%s\"\n", i.Fact, i.Source, i.Quote)
			fmt.Fprintf(&b, "  - dated: %s · checked: %s · status: %s\n", i.Dated, i.Checked, i.stored)
		}
	}
	return []byte(b.String()), nil
}

// save replaces path atomically, so a reader never sees half a file.
func (f File) save(path string) error {
	data, err := f.markdown()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".finding-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }() // gone already after a rename
	_, werr := tmp.Write(data)
	if cerr := tmp.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		return werr
	}
	return os.Rename(tmp.Name(), path)
}
