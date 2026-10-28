// Package extract implements main-content extraction with go-trafilatura.
//
// Trafilatura is the best-measured open extractor on the public benchmarks: F1
// 0.960 on the article-extraction benchmark, and the strongest precision of the
// heuristic family on the broader WCXB set. Precision is what matters here — a
// tool that reads a page to an agent should not spend the agent's context on
// navigation, cookie banners and footers.
//
// It is a plugin because it is a part, not the whole. A better extractor should
// be a new package implementing contracts.Extractor, not a change to the mapper.
//
// The extractor is also deliberately conservative about claiming success: on a
// listing page or an application screen there is no main content to find, and it
// says so rather than returning a fragment, so the caller can fall back to the
// raw page text.
package extract

import (
	"context"
	"strings"

	trafilatura "github.com/markusmobius/go-trafilatura"

	"openwebhands/contracts"
)

// Extractor implements contracts.Extractor.
type Extractor struct {
	// minChars is how much text must survive extraction before it is considered a
	// real result. Below this, the page is not an article and the caller's own
	// text is a better answer than a fragment.
	minChars int
}

// New returns the trafilatura-backed extractor.
func New() *Extractor { return &Extractor{minChars: 200} }

// Extract returns the page's main content.
func (e *Extractor) Extract(ctx context.Context, html, pageURL string) (string, bool) {
	if strings.TrimSpace(html) == "" {
		return "", false
	}
	// Respect cancellation: extraction is CPU work on a possibly large document.
	select {
	case <-ctx.Done():
		return "", false
	default:
	}

	opts := trafilatura.Options{
		// Favour precision: boilerplate that reaches the agent costs context and
		// misleads it, and the raw-text fallback already covers the pages where
		// precision throws too much away.
		Focus: trafilatura.FavorPrecision,
		// When trafilatura's own heuristics come up empty, let Readability and
		// Dom Distiller try. This is the best of three algorithms behind one call,
		// and it only costs time on the pages that need it.
		EnableFallback:  true,
		ExcludeComments: true,
		ExcludeTables:   false,
		IncludeLinks:    false,
		IncludeImages:   false,
		Deduplicate:     true,
	}

	res, err := trafilatura.Extract(strings.NewReader(html), opts)
	if err != nil || res == nil {
		return "", false
	}
	text := strings.TrimSpace(res.ContentText)
	if len(text) < e.minChars {
		return "", false
	}
	return text, true
}

// compile-time proof it satisfies the contract.
var _ contracts.Extractor = (*Extractor)(nil)
