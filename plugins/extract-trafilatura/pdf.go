package extract

import (
	"bytes"
	"context"
	"strings"

	"github.com/ledongthuc/pdf"

	"agentbrowser/contracts"
)

// PDF implements contracts.PDFReader.
type PDF struct {
	// minChars is how much text must come out before it counts as a read. A
	// scanned document yields nothing, and an empty string is not an answer.
	minChars int
}

// NewPDF returns the PDF text extractor.
func NewPDF() *PDF { return &PDF{minChars: 20} }

// Text returns the PDF's text, page by page.
func (p *PDF) Text(ctx context.Context, data []byte) (string, bool) {
	if len(data) == 0 {
		return "", false
	}
	select {
	case <-ctx.Done():
		return "", false
	default:
	}

	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", false
	}
	var sb strings.Builder
	for i := 1; i <= r.NumPage(); i++ {
		select {
		case <-ctx.Done():
			return "", false
		default:
		}
		page := r.Page(i)
		if page.V.IsNull() {
			continue
		}
		text, terr := page.GetPlainText(nil)
		if terr != nil {
			continue
		}
		sb.WriteString(text)
		sb.WriteString("\n")
	}
	out := strings.TrimSpace(sb.String())
	if len(out) < p.minChars {
		return "", false
	}
	return out, true
}

var _ contracts.PDFReader = (*PDF)(nil)
