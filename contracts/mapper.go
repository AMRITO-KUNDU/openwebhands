package contracts

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

type PageMapper interface {
	// Locator returns the identifier a handle resolves to, so a caller can hand
	// the same element to the tab directly. Visual grounding needs this: the
	// picture must name the elements the text outline named.
	Locator(handle string) (string, bool)

	// Map returns the page's interactive elements as a compact, indexed list.
	Map(ctx context.Context, tab Tab) (PageView, error)

	// Diff computes the difference between two page states, so an agent can be
	// told only what changed rather than re-reading the whole page.
	Diff(before, after PageView) PageDelta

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
	// Tokens is the size of the outline, so a caller can see what this look cost.
	Tokens int
	// Delta is what changed since the previous look of this page, and nil on the
	// first look or after a navigation. It is what lets the default view cost one
	// line instead of a whole page.
	Delta *PageDelta
	// Unchanged is how many targets read exactly as they did last time.
	Unchanged int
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

// String renders the delta as a semantic summary for a CLI or an LLM.
//
// The old flat "+[id] role 'name'" format required the agent to decode each
// line from scratch. The new format answers "what changed and where?" directly:
// added elements are grouped by landmark section, removed elements are counted
// (not listed — the agent already knew them), and value changes are shown inline.
func (d PageDelta) String() string {
	var sb strings.Builder

	// Navigation context: leads with URL change so the agent knows where it landed.
	if d.FromURL != d.ToURL && d.ToURL != "" {
		fmt.Fprintf(&sb, "Navigated to: %s\n", d.ToURL)
	}

	// Changed values — always show these explicitly (the agent needs the new value).
	for _, e := range d.Changed {
		label := e.Name
		if label == "" {
			label = e.Role
		}
		fmt.Fprintf(&sb, "Changed: [%s] %s = %q\n", e.Handle, clip(label, compactNameChars), e.Value)
	}

	// Added elements — group by landmark section.
	if len(d.Added) > 0 {
		grouped := groupByLandmark(d.Added)
		for _, g := range grouped {
			visible := filterBoilerplate(g.elements)
			if len(visible) == 0 {
				continue
			}
			if g.section != "" {
				fmt.Fprintf(&sb, "%s:\n", g.section)
			} else {
				sb.WriteString("New:\n")
			}
			const sectionCap = 12
			for i, e := range visible {
				if i >= sectionCap {
					fmt.Fprintf(&sb, "  … and %d more (use browser_find to reach by name)\n", len(visible)-sectionCap)
					break
				}
				fmt.Fprintf(&sb, "  %s", targetLine(e))
			}
		}
	}

	// Removed elements — count by role, not listed (agent already saw them).
	if len(d.Removed) > 0 {
		counts := make(map[string]int)
		for _, e := range d.Removed {
			counts[e.Role]++
		}
		parts := make([]string, 0, len(counts))
		for role, n := range counts {
			if n == 1 {
				parts = append(parts, "1 "+role)
			} else {
				parts = append(parts, fmt.Sprintf("%d %ss", n, role))
			}
		}
		fmt.Fprintf(&sb, "Removed: %s from previous page\n", strings.Join(parts, ", "))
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

// Compact renders the actionable elements grouped by landmark section so an
// agent immediately understands what each part of the page is for. Boilerplate
// (timestamps, footer links, single-character links) is filtered before display;
// it is never gone — browser_find still reaches every element by name.
//
// Sections map to WAI-ARIA landmark roles: navigation, main, form, search,
// banner (site header), contentinfo (footer). An element that sits under no
// landmark lands in a catch-all group at the end.
func (v PageView) Compact() string {
	var sb strings.Builder

	// The whole point of the delta: a page that did not change costs one line, not
	// a second copy of itself. Before this, the default view re-rendered every
	// target on every call and the delta only existed in the full outline.
	if d := v.Delta; d != nil {
		if len(d.Added) == 0 && len(d.Changed) == 0 && len(d.Removed) == 0 {
			// No title, no URL: the caller already knows which page this is, and
			// paying for the header on every no-op step is the tax this removes.
			fmt.Fprintf(&sb, "no change since the last look (%d unchanged — act on any by name)\n", v.Unchanged)
			return sb.String()
		}
		fmt.Fprintf(&sb, "Page: %q (%s)\ndelta since the last look: %d added, %d changed, %d gone (%d unchanged)\n",
			v.Title, v.URL, len(d.Added), len(d.Changed), len(d.Removed), v.Unchanged)
		for _, e := range d.Added {
			fmt.Fprintf(&sb, "  +%s", targetLine(e))
		}
		for _, e := range d.Changed {
			fmt.Fprintf(&sb, "  ~%s", targetLine(e))
		}
		for _, e := range d.Removed {
			fmt.Fprintf(&sb, "  -[%s] %s \"%s\"\n", e.Handle, e.Role, e.Name)
		}
		return sb.String()
	}

	fmt.Fprintf(&sb, "Page: %q (%s)\n", v.Title, v.URL)
	grouped := groupByLandmark(v.Targets)
	const sectionCap = 15
	total := 0
	for _, g := range grouped {
		visible := filterBoilerplate(g.elements)
		if len(visible) == 0 {
			continue
		}
		if g.section != "" {
			fmt.Fprintf(&sb, "\n%s:\n", g.section)
		} else if len(grouped) > 1 {
			sb.WriteString("\nOther actions:\n")
		}
		for i, e := range visible {
			if i >= sectionCap {
				fmt.Fprintf(&sb, "  … and %d more (use browser_find to reach by name)\n", len(visible)-sectionCap)
				break
			}
			fmt.Fprintf(&sb, "  %s", targetLine(e))
			total++
		}
	}
	if total == 0 {
		// Fallback: nothing survived the boilerplate filter — show everything raw.
		for _, e := range v.Targets {
			sb.WriteString(targetLine(e))
		}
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

// landmarkSection is an ordered (landmark-role → display-heading) entry.
type landmarkSection struct {
	role    string
	heading string
}

// landmarkOrder defines the display order and human-readable headings for each
// WAI-ARIA landmark role. Sections appear in this order in Compact() output.
var landmarkOrder = []landmarkSection{
	{"banner", "Site header"},
	{"navigation", "Navigation"},
	{"search", "Search"},
	{"main", "Main content"},
	{"form", "Form"},
	{"complementary", "Sidebar"},
	{"contentinfo", "Footer"},
	{"region", "Region"},
}

// elementGroup is a named bucket of elements from one landmark region.
type elementGroup struct {
	section  string // human-readable heading, e.g. "Navigation"; empty = ungrouped
	elements []Element
}

// groupByLandmark partitions elements by their "landmark" attr (set by the AX
// tree walker in mapper-zerodom) and returns groups in the order defined by
// landmarkOrder. Elements without a landmark attr land in a final catch-all group.
func groupByLandmark(elements []Element) []elementGroup {
	buckets := make(map[string][]Element)
	for _, e := range elements {
		lm := e.Attrs["landmark"]
		buckets[lm] = append(buckets[lm], e)
	}

	var out []elementGroup
	seen := make(map[string]bool)
	for _, ls := range landmarkOrder {
		if elems, ok := buckets[ls.role]; ok {
			out = append(out, elementGroup{section: ls.heading, elements: elems})
			seen[ls.role] = true
		}
	}
	// Any landmark roles not in the ordered list (custom regions, etc.).
	for lm, elems := range buckets {
		if lm != "" && !seen[lm] {
			out = append(out, elementGroup{section: strings.Title(lm), elements: elems}) //nolint:staticcheck
		}
	}
	// Ungrouped elements last.
	if elems, ok := buckets[""]; ok && len(elems) > 0 {
		out = append(out, elementGroup{section: "", elements: elems})
	}
	return out
}

// FilterBoilerplate removes noise elements from a list, returning the survivors.
// Nothing is deleted from the page; browser_find still reaches everything.
// This is an exported alias so protocol plugins can use the same filter without
// duplicating the rules.
func FilterBoilerplate(elements []Element) []Element { return filterBoilerplate(elements) }

// TargetLine renders one actionable element as a single line. Exported so
// protocol plugins can format individual elements consistently.
func TargetLine(e Element) string { return targetLine(e) }

// filterBoilerplate removes noise elements from a list, returning the survivors.
// Nothing is deleted from the page; browser_find still reaches everything.
func filterBoilerplate(elements []Element) []Element {
	out := make([]Element, 0, len(elements))
	for _, e := range elements {
		if !isBoilerplate(e) {
			out = append(out, e)
		}
	}
	return out
}

// reBoilerplate matches element names that are pure noise: relative timestamps
// ("3 hours ago"), comment counts ("42 comments"), bare numbers, and single
// symbols. These are common on news/forum pages and add zero navigational value.
var reBoilerplate = regexp.MustCompile(
	`(?i)^\s*(\d+\s*(hours?|minutes?|seconds?|days?|weeks?|months?)\s*ago` +
		`|\d+\s*comments?` +
		`|\d+\s*points?` +
		`|\d+` +
		`|[^\p{L}\p{N}]{1,3}` +
		`)\s*$`,
)

// boilerplateNames is an exact-match set of link/button names that are page
// furniture rather than content the agent needs to act on.
var boilerplateNames = map[string]bool{
	"hide": true, "past": true, "web": true, "privacy": true,
	"security": true, "contact": true, "legal": true, "terms": true,
	"cookie policy": true, "accessibility": true, "sitemap": true,
	"rss": true, "atom": true, "api": true, "advertise": true,
	"careers": true, "press": true, "blog": true,
}

// isBoilerplate reports whether an element is page furniture that an agent does
// not need to see in a compact view. The rules target high-frequency noise
// (timestamps, counts, footer labels) without touching real content.
func isBoilerplate(e Element) bool {
	name := strings.TrimSpace(e.Name)
	// Single character or empty name with no meaningful action.
	if len([]rune(name)) <= 1 && e.Action == "" {
		return true
	}
	// Known footer/boilerplate link names (case-insensitive exact match).
	if boilerplateNames[strings.ToLower(name)] {
		return true
	}
	// Timestamp / count patterns.
	if (e.Role == "link" || e.Role == "button" || e.Role == "") && reBoilerplate.MatchString(name) {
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
	Truncated  bool
	TotalChars int
}
