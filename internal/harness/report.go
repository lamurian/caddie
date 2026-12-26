package harness

import (
	"fmt"
	"strings"
)

// render writes the report in Markdown, so that it can be pasted into the
// results.
func render(runs []run, tables []table) string {
	var b strings.Builder
	b.WriteString("# Harness check\n\n")
	head := []string{}
	for _, r := range runs {
		head = append(head, r.label)
		fmt.Fprintf(&b, "- %s: %s, made %s at commit %s, harness: `%s`\n", r.label, r.path,
			r.info.Date, r.info.Commit, orNone(strings.Join(r.command, " ")))
	}
	b.WriteString("\n## Summary\n\n")
	header(&b, "scenario", head)
	for _, t := range tables {
		line(&b, t.id, t.status, t.between())
	}
	for _, t := range tables {
		if !t.ran() {
			continue
		}
		fmt.Fprintf(&b, "\n## %s\n\n", t.id)
		header(&b, "check", head)
		for _, r := range t.rows {
			line(&b, r.name, r.cells, r.between())
		}
		if len(t.notes) > 0 {
			b.WriteString("\n")
		}
		for _, n := range t.notes {
			fmt.Fprintf(&b, "- %s\n", n)
		}
	}
	return b.String()
}

func header(b *strings.Builder, first string, labels []string) {
	line(b, first, labels, "between runs")
	b.WriteString(strings.Repeat("|---", len(labels)+2) + "|\n")
}

func line(b *strings.Builder, first string, cells []string, last string) {
	escape := strings.NewReplacer("|", "\\|", "\n", " ")
	b.WriteString("| " + escape.Replace(first) + " |")
	for _, c := range append(cells, last) {
		b.WriteString(" " + escape.Replace(c) + " |")
	}
	b.WriteString("\n")
}
