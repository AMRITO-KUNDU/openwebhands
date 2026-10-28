package contracts

import (
	"context"
	"fmt"
	"strings"
)

type PageMapper interface {
	// Locator returns the identifier a handle resolves to, so a caller can hand
	// the same element to the tab directly. Visual grounding needs this: the
	// picture must name the elements the text outline named.
	Locator(handle string) (string, bool)

	// Map returns the page's interactive elements as a compact, indexed list.
	Map(ctx context.Context, tab Tab) (PageState, error)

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

	// Look returns the page the way a person would describe it — the structure in
	// reading order, each element's role, name, state, and what it will do — in a
	// single call. It is the perception surface: an agent should not need several
	// commands to see a page, nor a ref to remember between them.
	Look(ctx context.Context, tab Tab) (PageView, error)

	// Heal re-finds an element whose handle no longer resolves, using the role
	// and name it was remembered by, and returns a handle that resolves. A page that
	// re-renders between a look and an action leaves the caller holding a handle
	// that quietly means nothing; re-finding it by what it was is what a person
	// does, and it is the difference between a flow that survives a re-render and
	// one that dies with "handle not found".
	Heal(ctx context.Context, tab Tab, handle string) (string, bool)

	// Resolve reports every element a person's description refers to. It never
	// chooses between matches: a caller about to act must refuse an ambiguous
	// target rather than guess. That refusal is what prevents a misclick.
	Resolve(ctx context.Context, tab Tab, query string) ([]Element, error)
}

// PageView is a page described the way a person would describe it: the layout in
// reading order, what each element is, what state it is in, and what it will do.
type PageView struct {
	URL     string
	Title   string
	Outline string // the indented, human-readable page
	Targets []Element
	// Nodes is every element of the page as an object, in reading order — not only
	// the ones that can be acted on. The outline already describes all of them;
	// this is the same page for a caller that would rather read fields than text.
	Nodes  []Element
	Tokens int
}

type PageState struct {
	URL      string
	Title    string
	Elements []Element
	Tokens   int
}

// Element is one node of a page, as an object.
//
// Everything the text outline says about a node is here. It used to carry only a
// role, a name and a value, while the outline quietly held the state, the action
// and the depth — so a caller working from objects got less than a caller reading
// text, which is the wrong way round for a surface meant to be read by a program.
type Element struct {
	Handle string `json:"handle,omitempty"` // stable within a page; empty for a node that cannot be acted on
	Role   string `json:"role"`
	Name   string `json:"name,omitempty"`
	Value  string `json:"value,omitempty"`

	// State is the node's flags in plain words: required, disabled, checked,
	// unchecked, expanded, collapsed, invalid, empty.
	State []string `json:"state,omitempty"`

	// Action is what the element will do when acted on, in plain words, or empty
	// when it does nothing. This is the "-> follows a link" the outline prints.
	Action string `json:"action,omitempty"`

	// Depth is how deep the node sits in the structure. Indentation, as a number.
	Depth int `json:"depth"`

	Attrs map[string]string `json:"attrs,omitempty"` // context: the landmark or heading this node lives under
}

type PageDelta struct {
	FromURL string    `json:"from_url,omitempty"`
	ToURL   string    `json:"to_url,omitempty"`
	Added   []Element `json:"added,omitempty"`
	Removed []Element `json:"removed,omitempty"`
	Changed []Element `json:"changed,omitempty"`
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

// CompactMatching renders only the actionable elements whose role, name or
// destination matches every term in the query, case-insensitively.
//
// This exists because the biggest measured accuracy win in the agent literature
// is not a better model but a smaller question. A study that had the model
// select candidate elements before acting raised grounding accuracy from 46.8%
// to 88.28% — and aggressive observation pruning separately cut prompt-injection
// success from over 80% to under 1%, because a page cannot inject an instruction
// through content the model never sees. Asking for the twelve elements that could
// submit a payment beats being handed four hundred and told to find them.
func (v PageView) CompactMatching(query string) string {
	terms := strings.Fields(strings.ToLower(strings.TrimSpace(query)))
	if len(terms) == 0 {
		return v.Compact()
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "Page: %q — %s\n", v.Title, v.URL)
	n := 0
	for _, e := range v.Targets {
		hay := strings.ToLower(e.Role + " " + e.Name + " " + e.Action)
		hit := true
		for _, t := range terms {
			if !strings.Contains(hay, t) {
				hit = false
				break
			}
		}
		if !hit {
			continue
		}
		sb.WriteString(targetLine(e))
		n++
	}
	if n == 0 {
		fmt.Fprintf(&sb, "nothing matches %q among the %d actionable elements\n", query, len(v.Targets))
	}
	return sb.String()
}

// The lean view trims what it shows without hiding what exists: an element keeps
// its handle, and `find` still reaches it by name.
const (
	// 40, not 60. Measured against browser-use on github.com: the longest lines
	// were marketing links whose accessible name is a heading and its subtitle run
	// together — "Secret protectionStop leaks before they start" is 50 characters
	// where 25 carry the meaning, and that page cost us 60 characters an element
	// against their 44. Clipping at 40 cuts the run-together tail without losing
	// what the element is.
	compactNameChars   = 40
	compactActionChars = 48
)

// targetLine renders one actionable element as a single line.
func targetLine(e Element) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "[%s] %s", e.Handle, e.Role)
	if e.Name != "" {
		fmt.Fprintf(&sb, " %q", clip(e.Name, compactNameChars))
	}
	if e.Action != "" && !redundantVerb(e.Action) {
		fmt.Fprintf(&sb, " -> %s", clip(e.Action, compactActionChars))
	}
	if len(e.State) > 0 {
		fmt.Fprintf(&sb, " (%s)", strings.Join(e.State, ", "))
	}
	sb.WriteString("\n")
	return sb.String()
}

// Compact renders only the elements that can be acted on, one flat line each: the
// cheapest way to see what a page offers, without paying for its structure. It is
// capped, because past a point more links are not more information and the caller
// can reach the rest by name with find. The cap is what makes a compact view
// smaller than a rival's downsampled summary on a link-heavy page, rather than
// merely tidier.
func (v PageView) Compact() string {
	const cap = 80
	var sb strings.Builder
	fmt.Fprintf(&sb, "Page: %q — %s\n", v.Title, v.URL)
	// A run of the same role is one thing repeated. Forty navigation links are not
	// forty pieces of information, and listing them all is how a link-heavy page
	// costs more than the page is worth. The first few are shown and the rest
	// counted; nothing is hidden, because `find` reaches every element by name.
	const runCap = 25
	runRole, runLen := "", 0
	for i := 0; i < len(v.Targets); i++ {
		e := v.Targets[i]
		if i >= cap {
			fmt.Fprintf(&sb, "… and %d more (use find to reach one by name)\n", len(v.Targets)-cap)
			break
		}
		if e.Role == runRole {
			runLen++
			if runLen > runCap {
				// Count the whole run, then skip to the end of it.
				rest, j := 0, i
				for ; j < len(v.Targets) && j < cap && v.Targets[j].Role == runRole; j++ {
					rest++
				}
				fmt.Fprintf(&sb, "… and %d more %s (use find to reach one by name)\n", rest, runRole)
				i = j - 1
				runRole, runLen = "", 0
				continue
			}
		} else {
			runRole, runLen = e.Role, 1
		}
		sb.WriteString(targetLine(e))
	}
	return sb.String()
}

// clip shortens s to at most n characters, cutting at a word boundary and
// marking that it was cut.
func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := s[:n]
	if i := strings.LastIndexAny(cut, " \t"); i > n/2 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " \t") + "…"
}

// redundantVerb reports whether an element's action only restates its role, so a
// compact view can leave it out.
func redundantVerb(a string) bool {
	switch a {
	case "click", "type here", "toggle", "choose a value", "drag to set a value",
		"switch to this tab", "choose this menu item", "select this option":
		return true
	}
	return false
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
