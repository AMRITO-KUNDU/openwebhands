package extract

import (
	"context"
	"os"
	"strings"
	"testing"
)

// TestPDFReadsRealText: a PDF is not HTML, and Chrome's viewer exposes nothing at
// all, so this is the only way a browser can read one.
func TestPDFReadsRealText(t *testing.T) {
	data, err := os.ReadFile("testdata/sample.pdf")
	if err != nil {
		t.Skip("no sample.pdf")
	}
	got, ok := NewPDF().Text(context.Background(), data)
	if !ok {
		t.Fatal("expected text from a text-layer PDF")
	}
	if !strings.Contains(strings.ToLower(got), "sign") {
		t.Errorf("expected the fixture's text, got %q", got[:min(120, len(got))])
	}
}

// TestPDFRefusesRubbish: a scanned document or a corrupt file yields no text, and
// saying so is better than returning an empty read as though it succeeded.
func TestPDFRefusesRubbish(t *testing.T) {
	p := NewPDF()
	if _, ok := p.Text(context.Background(), []byte("not a pdf at all")); ok {
		t.Error("expected false for a non-PDF")
	}
	if _, ok := p.Text(context.Background(), nil); ok {
		t.Error("expected false for empty input")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
