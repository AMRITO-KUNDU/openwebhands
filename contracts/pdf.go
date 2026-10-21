package contracts

import "context"

// PDFReader turns a PDF into its text.
//
// It is separate from Extractor because a PDF is not HTML and the two have
// nothing in common but their purpose. Chrome renders a PDF in a viewer that
// exposes nothing to the page — no DOM, no text, not even a title — so a browser
// cannot read one by looking at it, however good its perception of HTML is.
type PDFReader interface {
	// Text returns the text of a PDF. ok is false when there is none to be had:
	// a scanned document is a picture of words, and saying so is better than
	// handing the caller an empty page as though it were a read.
	Text(ctx context.Context, data []byte) (string, bool)
}
