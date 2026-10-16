package contracts

import (
	"context"
	"fmt"
	"strings"
)

type PageMapper interface {
	// Map returns the page's interactive elements as a compact, indexed list.
	Map(ctx context.Context, tab Tab) (PageState, error)

	// Snapshot returns the page's accessibility tree as compact text (roles and
	// names) — the engine-native, LLM-friendly view of a page.
	Snapshot(ctx context.Context, tab Tab) (string, error)

	// Diff computes the difference between two page states, so an agent can be
	// told only what changed rather than re-reading the whole page.
	Diff(before, after PageState) PageDelta

	// Read returns the page's readable text (not just interactive elements),
	// capped at a token budget. This is what lets an agent understand a page
	// well enough to decide where to navigate next.
	Read(ctx context.Context, tab Tab, opts ReadOptions) (PageContent, error)

	// Find returns elements matching a locator query, each with a stable ref.
	// by is "text" (default), "regex" or "role". It reports what matches and
	// never decides which one to use — that is the caller's job.
	Find(ctx context.Context, tab Tab, query, by string) ([]Element, error)
}

type PageState struct {
	URL      string
	Title    string
	Elements []Element
	Tokens   int
}

type Element struct {
	Handle string
	Role   string
	Name   string
	Value  string
	Attrs  map[string]string
}

type PageDelta struct {
	FromURL string
	ToURL   string
	Added   []Element
	Removed []Element
	Changed []Element
}

// Empty reports whether the delta carries no information at all.
func (d PageDelta) Empty() bool {
	return d.FromURL == d.ToURL && len(d.Added) == 0 && len(d.Removed) == 0 && len(d.Changed) == 0
}

// String renders the delta compactly for a CLI or an LLM.
func (d PageDelta) String() string {
	var sb strings.Builder
	if d.FromURL != d.ToURL && d.ToURL != "" {
		fmt.Fprintf(&sb, "URL: %s\n", d.ToURL)
	}
	for _, e := range d.Added {
		fmt.Fprintf(&sb, "+[%s] %s '%s'\n", e.Handle, e.Role, e.Name)
	}
	for _, e := range d.Removed {
		fmt.Fprintf(&sb, "-%s '%s'\n", e.Role, e.Name)
	}
	for _, e := range d.Changed {
		fmt.Fprintf(&sb, "~[%s] %s '%s' = %q\n", e.Handle, e.Role, e.Name, e.Value)
	}
	return strings.TrimRight(sb.String(), "\n")
}

// ReadOptions controls how much page text is returned.
type ReadOptions struct {
	// MaxChars caps the returned text (default 8000). The agent can page
	// further with Offset.
	MaxChars int
	// Offset starts reading from this character position, for long pages.
	Offset int
	// Selector restricts reading to a subtree (CSS selector, default "body").
	Selector string
}

// PageContent is readable page text plus its cost.
type PageContent struct {
	URL        string
	Title      string
	Text       string
	Tokens     int
	Truncated  bool
	TotalChars int
}
