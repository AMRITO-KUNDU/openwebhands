package contracts

import "context"

// Extractor turns a page's HTML into the content a person would actually read:
// the article or the body of the page, without navigation, ads, cookie banners
// and footers.
//
// It is an interface because it is a part, not the whole. The best-measured
// extractor today is trafilatura (F1 0.960 on the article-extraction benchmark),
// but the field moves, and a better one should be a new plugin rather than a
// rewrite of the mapper. The mapper falls back to the raw page text when an
// extractor is absent or finds nothing, so this is an optimisation, not a
// dependency.
type Extractor interface {
	// Extract returns the main content as plain text. ok is false when the
	// extractor found nothing worth keeping — a listing page, a search results
	// page, an application screen — in which case the caller should fall back to
	// the raw text rather than return an empty read.
	Extract(ctx context.Context, html string, pageURL string) (content string, ok bool)
}
