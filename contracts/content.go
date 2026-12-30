package contracts

import "context"

// ReadOptions separates document reading from live action perception. Main
// requests a unique visible main/article landmark, falling back to the body.
type ReadOptions struct {
	Format string `json:"format,omitempty"`
	Main   bool   `json:"main,omitempty"`
}

// RenderedDocument is the sanitized, visible DOM content supplied by a driver.
// The reader never fetches another URL or runs page-provided code.
type RenderedDocument struct {
	URL, Title, Scope, Content string
}

type RenderedDocumentSource interface {
	RenderedDocument(context.Context, ReadOptions) (RenderedDocument, error)
}

type ReadResult struct {
	URL    string `json:"url"`
	Title  string `json:"title"`
	Scope  string `json:"scope"`
	Format string `json:"format"`
	Text   string `json:"text"`
}

type ContentReader interface {
	Read(context.Context, Tab, ReadOptions) (ReadResult, error)
}
