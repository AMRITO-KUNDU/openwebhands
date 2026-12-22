package browser

// PDF rendering: the page as paper, with the margins and format a caller asks for.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"strings"
)

func (t *CDPTab) PDF(ctx context.Context, opts contracts.PDFOptions) ([]byte, error) {
	params := map[string]any{
		"landscape":         opts.Landscape,
		"printBackground":   opts.PrintBackground,
		"preferCSSPageSize": opts.PreferCSSPageSize,
	}
	if opts.Width > 0 {
		params["paperWidth"] = opts.Width
	}
	if opts.Height > 0 {
		params["paperHeight"] = opts.Height
	}
	if opts.Width == 0 && opts.Height == 0 && opts.Format != "" {
		if w, h, ok := paperSize(opts.Format); ok {
			params["paperWidth"], params["paperHeight"] = w, h
		}
	}
	if opts.Scale > 0 {
		params["scale"] = opts.Scale
	}
	if opts.Margin.Top > 0 {
		params["marginTop"] = opts.Margin.Top
	}
	if opts.Margin.Right > 0 {
		params["marginRight"] = opts.Margin.Right
	}
	if opts.Margin.Bottom > 0 {
		params["marginBottom"] = opts.Margin.Bottom
	}
	if opts.Margin.Left > 0 {
		params["marginLeft"] = opts.Margin.Left
	}
	if opts.DisplayHeaderFooter {
		params["displayHeaderFooter"] = true
		params["headerTemplate"] = opts.HeaderTemplate
		params["footerTemplate"] = opts.FooterTemplate
	}

	raw, err := t.CallCDP(ctx, "Page.printToPDF", params)
	if err != nil {
		return nil, fmt.Errorf("print to PDF: %w", err)
	}
	var out struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("print to PDF: %w", err)
	}
	pdf, err := base64.StdEncoding.DecodeString(out.Data)
	if err != nil {
		return nil, fmt.Errorf("print to PDF: decode: %w", err)
	}
	return pdf, nil
}

// paperSize is a named page size in inches.

func paperSize(format string) (float64, float64, bool) {
	switch strings.ToUpper(strings.TrimSpace(format)) {
	case "A4":
		return 8.27, 11.69, true
	case "A3":
		return 11.69, 16.54, true
	case "A5":
		return 5.83, 8.27, true
	case "LETTER":
		return 8.5, 11, true
	case "LEGAL":
		return 8.5, 14, true
	case "TABLOID":
		return 11, 17, true
	}
	return 0, 0, false
}

// SetViewportSize resizes the emulated viewport.
