package posting

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// PDFToText passes the PDF on standard input and reads standard output,
// without a shell.
func TestPDFToText(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "pdftotext")
	script := "#!/bin/sh\necho \"args: $*\"\ncat\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := PDFToText(bin)(context.Background(), []byte("%PDF-fictional"))
	if err != nil || got != "args: -q -layout -enc UTF-8 -l 30 - -\n%PDF-fictional" {
		t.Errorf("got %q, %v", got, err)
	}
	if _, err := PDFToText(filepath.Join(t.TempDir(), "absent"))(context.Background(), nil); err == nil {
		t.Error("a missing program must fail")
	}
}

func TestCappedOutput(t *testing.T) {
	c := &capped{left: 4}
	for _, part := range []string{"abc", "def", "g"} {
		if n, err := c.Write([]byte(part)); n != len(part) || err != nil {
			t.Fatal(n, err)
		}
	}
	if got := c.buf.String(); got != "abcd" || strings.Contains(got, "g") {
		t.Errorf("got %q", got)
	}
}
