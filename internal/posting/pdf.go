package posting

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"time"
)

const (
	pdfTimeout = 30 * time.Second
	pdfPages   = "30"
	pdfOutput  = 1 << 20 // bytes of text read
)

// PDFText turns a PDF into its text; nil when pdftotext is not installed.
type PDFText func(ctx context.Context, pdf []byte) (string, error)

// PDFToText runs the pdftotext at bin, without a shell, with the PDF on its
// standard input.
func PDFToText(bin string) PDFText { return pdfToText(bin, pdfPages) }

// PDFToTextUpTo is PDFToText for a known document that is longer than a
// linked page is read: it reads at most pages pages.
func PDFToTextUpTo(bin string, pages int) PDFText { return pdfToText(bin, strconv.Itoa(pages)) }

func pdfToText(bin, pages string) PDFText {
	return func(ctx context.Context, pdf []byte) (string, error) {
		ctx, cancel := context.WithTimeout(ctx, pdfTimeout)
		defer cancel()
		cmd := exec.CommandContext(ctx, bin, "-q", "-layout", "-enc", "UTF-8", "-l", pages, "-", "-")
		cmd.Stdin = bytes.NewReader(pdf)
		cmd.WaitDelay = time.Second
		out := &capped{left: pdfOutput}
		cmd.Stdout = out
		if err := cmd.Run(); err != nil {
			return "", fmt.Errorf("pdftotext: %w", err)
		}
		return out.buf.String(), nil
	}
}

// capped keeps the first left bytes written and drops the rest.
type capped struct {
	buf  bytes.Buffer
	left int
}

func (c *capped) Write(p []byte) (int, error) {
	n := min(len(p), c.left)
	c.left -= n
	if _, err := io.Writer(&c.buf).Write(p[:n]); err != nil {
		return 0, err
	}
	return len(p), nil
}
