package stagehand

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"openwebhands/contracts"
)

// The page capabilities that make this feel like a browser rather than a
// scraper: read the document it was given, look at the page as a phone would,
// patch a page you do not own, drag something onto something else, scroll, and
// wait for the page's own condition.

// PagePDFOptions configures PDF rendering.
type PagePDFOptions struct {
	Format              *string    `json:"format,omitempty"`
	Landscape           *bool      `json:"landscape,omitempty"`
	PrintBackground     *bool      `json:"print_background,omitempty"`
	Scale               *float64   `json:"scale,omitempty"`
	Width               *float64   `json:"width,omitempty"`
	Height              *float64   `json:"height,omitempty"`
	Margin              *PDFMargin `json:"margin,omitempty"`
	PreferCSSPageSize   *bool      `json:"prefer_css_page_size,omitempty"`
	DisplayHeaderFooter *bool      `json:"display_header_footer,omitempty"`
	HeaderTemplate      *string    `json:"header_template,omitempty"`
	FooterTemplate      *string    `json:"footer_template,omitempty"`
	Timeout             *float64   `json:"timeout,omitempty"`
}

// PDFMargin is a page margin in inches.
type PDFMargin struct {
	Top    *float64 `json:"top,omitempty"`
	Right  *float64 `json:"right,omitempty"`
	Bottom *float64 `json:"bottom,omitempty"`
	Left   *float64 `json:"left,omitempty"`
}

// PageViewportSize is a viewport in CSS pixels.
type PageViewportSize struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// PageWaitForFunctionOptions configures a condition wait.
type PageWaitForFunctionOptions struct {
	Timeout *float64 `json:"timeout,omitempty"`
	Polling *float64 `json:"polling,omitempty"`
}

// PDF renders the page to PDF bytes.
func (p *Page) PDF(ctx context.Context, options *PagePDFOptions) ([]byte, error) {
	opts := contracts.PDFOptions{PrintBackground: true, PreferCSSPageSize: false}
	if options != nil {
		if options.Format != nil {
			opts.Format = *options.Format
		}
		if options.Landscape != nil {
			opts.Landscape = *options.Landscape
		}
		if options.PrintBackground != nil {
			opts.PrintBackground = *options.PrintBackground
		}
		if options.Scale != nil {
			opts.Scale = *options.Scale
		}
		if options.Width != nil {
			opts.Width = *options.Width
		}
		if options.Height != nil {
			opts.Height = *options.Height
		}
		if options.PreferCSSPageSize != nil {
			opts.PreferCSSPageSize = *options.PreferCSSPageSize
		}
		if options.DisplayHeaderFooter != nil {
			opts.DisplayHeaderFooter = *options.DisplayHeaderFooter
		}
		if options.HeaderTemplate != nil {
			opts.HeaderTemplate = *options.HeaderTemplate
		}
		if options.FooterTemplate != nil {
			opts.FooterTemplate = *options.FooterTemplate
		}
		if m := options.Margin; m != nil {
			opts.Margin = contracts.PDFMargin{
				Top:    derefFloat(m.Top),
				Right:  derefFloat(m.Right),
				Bottom: derefFloat(m.Bottom),
				Left:   derefFloat(m.Left),
			}
		}
		if options.Timeout != nil && *options.Timeout > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, time.Duration(*options.Timeout)*time.Millisecond)
			defer cancel()
		}
	}
	pdf, err := p.tab.PDF(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("pdf: %w", err)
	}
	return pdf, nil
}

func derefFloat(v *float64) float64 {
	if v == nil {
		return 0
	}
	return *v
}

// SetViewportSize resizes the emulated viewport.
func (p *Page) SetViewportSize(ctx context.Context, size PageViewportSize) error {
	if err := p.tab.SetViewportSize(ctx, size.Width, size.Height); err != nil {
		return fmt.Errorf("set viewport size: %w", err)
	}
	return nil
}

// AddInitScript runs source in every document before the page's own scripts.
func (p *Page) AddInitScript(ctx context.Context, source string) error {
	if err := p.tab.AddInitScript(ctx, source); err != nil {
		return fmt.Errorf("add init script: %w", err)
	}
	return nil
}

// SetExtraHTTPHeaders adds headers to every request the page makes.
func (p *Page) SetExtraHTTPHeaders(ctx context.Context, headers map[string]string) error {
	if err := p.tab.SetExtraHTTPHeaders(ctx, headers); err != nil {
		return fmt.Errorf("set extra HTTP headers: %w", err)
	}
	return nil
}

// DragAndDrop drags one element onto another with real mouse events.
func (p *Page) DragAndDrop(ctx context.Context, startSelector, endSelector string) error {
	if err := p.tab.DragAndDrop(ctx, startSelector, endSelector); err != nil {
		return fmt.Errorf("drag and drop: %w", err)
	}
	return nil
}

// Scroll moves the viewport by a pixel delta.
func (p *Page) Scroll(ctx context.Context, dx, dy float64) error {
	if err := p.tab.Scroll(ctx, dx, dy); err != nil {
		return fmt.Errorf("scroll: %w", err)
	}
	return nil
}

// WaitForFunction blocks until a JavaScript expression is truthy.
func (p *Page) WaitForFunction(ctx context.Context, expression string, options *PageWaitForFunctionOptions) error {
	timeout := 30 * time.Second
	if options != nil && options.Timeout != nil && *options.Timeout > 0 {
		timeout = time.Duration(*options.Timeout) * time.Millisecond
	}
	if err := p.tab.WaitFor(ctx, expression, timeout); err != nil {
		return fmt.Errorf("wait for function: %w", err)
	}
	return nil
}

// EvaluateJSON runs an expression and decodes it into destination.
func (p *Page) EvaluateJSON(ctx context.Context, expression string, destination any) error {
	raw, err := p.Evaluate(ctx, expression)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, destination); err != nil {
		return fmt.Errorf("evaluate: decode result: %w", err)
	}
	return nil
}
