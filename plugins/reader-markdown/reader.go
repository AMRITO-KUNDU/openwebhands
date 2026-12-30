// Package reader is the built-in document reader. HTML-to-Markdown is handled
// by the upstream MIT-licensed converter, not a hand-built scraper.
package reader

import (
	"context"
	"fmt"
	"strings"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/strikethrough"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/table"
)

type Plugin struct{}

func (Plugin) Read(ctx context.Context, tab contracts.Tab, opts contracts.ReadOptions) (contracts.ReadResult, error) {
	if opts.Format == "" {
		opts.Format = "text"
	}
	if opts.Format != "text" && opts.Format != "markdown" {
		return contracts.ReadResult{}, fmt.Errorf("read format must be text or markdown")
	}
	source, ok := tab.(contracts.RenderedDocumentSource)
	if !ok {
		return contracts.ReadResult{}, fmt.Errorf("driver does not support visible document reading")
	}
	doc, err := source.RenderedDocument(ctx, opts)
	if err != nil {
		return contracts.ReadResult{}, err
	}
	text := doc.Content
	if opts.Format == "markdown" {
		conv := converter.NewConverter(converter.WithPlugins(base.NewBasePlugin(), commonmark.NewCommonmarkPlugin(commonmark.WithListEndComment(false)), table.NewTablePlugin(table.WithCellPaddingBehavior(table.CellPaddingBehaviorMinimal), table.WithSkipEmptyRows(true)), strikethrough.NewStrikethroughPlugin()))
		text, err = conv.ConvertString(doc.Content)
		if err != nil {
			return contracts.ReadResult{}, fmt.Errorf("convert visible document: %w", err)
		}
	}
	return contracts.ReadResult{URL: doc.URL, Title: doc.Title, Scope: doc.Scope, Format: opts.Format, Text: strings.TrimSpace(text)}, nil
}

var _ contracts.ContentReader = Plugin{}
