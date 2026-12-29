package openwebhands

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

// The page as text, in Client's snapshot format.
//
// Client's agent surface does not hand back a JSON array of elements: it
// prints a tree, one line per node, each with a bracketed id, and the agent acts
// by that id. This file produces the same text, so an agent written against
// their snapshot reads ours without a translator:
//
//	[0-1] heading: Sign in
//	[0-2] textbox: Email
//	[0-3] button: Sign in
//
// The ids are "<frame>-<index>"; the map beside the tree resolves each one to the
// locator that acts on it.

// SnapshotResult is what Page.Snapshot returns: the tree, and the maps from a
// bracketed id and a frame to what they stand for. The field names are theirs.
type SnapshotResult struct {
	// FormattedTree is the indented tree, exactly as it would be printed.
	FormattedTree string `json:"formattedTree"`
	// XPathMap resolves each id in the tree to a CSS selector or absolute XPath.
	XPathMap map[string]string `json:"xpathMap"`
	// URLMap is the document URL of each frame the tree covers.
	URLMap map[string]string `json:"urlMap"`
}

// PageSnapshotOptions configures a snapshot.
type PageSnapshotOptions struct {
	// IncludeIframes is accepted for compatibility. This build renders the top
	// document; controls inside frames are returned by Observe with deep:
	// selectors, which act the same way.
	IncludeIframes *bool `json:"includeIframes,omitempty"`
	// Timeout bounds the whole snapshot, in milliseconds. Zero means no bound.
	Timeout *int `json:"timeout,omitempty"`
	// Full keeps everything: no element cap, no tree cap, no name truncated and no
	// text cut. Use it when the whole page matters more than its size.
	Full *bool `json:"full,omitempty"`
}

// SnapshotFormatOptions filters a tree the way the CLI does.
type SnapshotFormatOptions struct {
	// MaxDepth keeps lines at this depth or shallower. Negative means no limit.
	MaxDepth int
	// Filter keeps lines matching a substring, or a /regexp/.
	Filter string
	// Compact drops the lines that carry nothing an agent can use.
	Compact bool
}

// Snapshot renders the page as Client's snapshot text.
func (p *Page) Snapshot(ctx context.Context, options *PageSnapshotOptions) (*SnapshotResult, error) {
	if options != nil && options.Timeout != nil && *options.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(*options.Timeout)*time.Millisecond)
		defer cancel()
	}
	var snap Snapshot
	var err error
	if options != nil && options.Full != nil && *options.Full {
		snap, err = p.elementsFull(ctx)
	} else {
		snap, err = p.elements(ctx)
	}
	if err != nil {
		return nil, err
	}
	tree, xpaths := formatTree(snap.Tree)
	urls := map[string]string{}
	if snap.URL != "" {
		urls["0"] = snap.URL
	}
	return &SnapshotResult{FormattedTree: tree, XPathMap: xpaths, URLMap: urls}, nil
}

// AgentSnapshot is the compact, accessibility-first view used by agent transports.
// Legacy Page.Snapshot retains its replayable XPath response shape.
func (p *Page) AgentSnapshot(ctx context.Context, options *PageSnapshotOptions) (*SnapshotResult, error) {
	return p.AgentSnapshotScoped(ctx, options, "")
}

func (p *Page) AgentSnapshotScoped(ctx context.Context, options *PageSnapshotOptions, selector string) (*SnapshotResult, error) {
	if options != nil && options.Timeout != nil && *options.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(*options.Timeout)*time.Millisecond)
		defer cancel()
	}
	provider, ok := p.tab.(contracts.AgentSnapshotter)
	if !ok {
		return nil, fmt.Errorf("driver does not support safe agent snapshots")
	}
	full := options != nil && options.Full != nil && *options.Full
	var snap contracts.Snapshot
	var err error
	if strings.TrimSpace(selector) != "" {
		scoped, ok := p.tab.(interface {
			AgentSnapshotScoped(context.Context, bool, string) (contracts.Snapshot, error)
		})
		if !ok {
			return nil, fmt.Errorf("driver does not support CSS scoped snapshots")
		}
		snap, err = scoped.AgentSnapshotScoped(ctx, full, selector)
	} else {
		snap, err = provider.AgentSnapshot(ctx, full)
	}
	if err != nil {
		return nil, err
	}
	tree, refs := formatTree(snap.Tree)
	if snap.Truncated {
		tree += "\nnotice: some passive text omitted; use full=true for all text."
	}
	return &SnapshotResult{FormattedTree: tree, XPathMap: refs}, nil
}

// formatTree renders nodes as their lines, two spaces per level, and returns the
// id → locator map beside it.
func formatTree(nodes []contracts.TreeNode) (string, map[string]string) {
	var b strings.Builder
	xpaths := make(map[string]string, len(nodes))
	for i, n := range nodes {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(strings.Repeat("  ", maxInt(n.Depth, 0)))
		if n.ID != "" {
			fmt.Fprintf(&b, "[%s] ", n.ID)
		}
		b.WriteString(n.Role)
		if name := cleanText(n.Name); name != "" {
			b.WriteString(": " + name)
		}
		// Flags once each, in one place, so a checkbox does not say [checked] twice.
		flags := make([]string, 0, 4)
		if n.Selected {
			flags = append(flags, "selected")
		}
		if n.Checked {
			flags = append(flags, "checked")
		}
		if n.Disabled {
			flags = append(flags, "disabled")
		}
		if n.State != "" {
			for _, flag := range strings.Split(n.State, ",") {
				if flag != "" && !contains(flags, flag) {
					flags = append(flags, flag)
				}
			}
		}
		if len(flags) > 0 {
			b.WriteString(" [" + strings.Join(flags, ",") + "]")
		}
		// What the control holds — not for an option, whose name already is its
		// value, nor for a checkbox, whose value is always "on".
		switch n.Role {
		case "option", "checkbox", "radio":
		default:
			if v := cleanText(n.Value); v != "" {
				b.WriteString(" = " + v)
			}
		}
		if len(n.Box) == 4 && (n.Box[2] > 0 || n.Box[3] > 0) {
			fmt.Fprintf(&b, " · %d×%d@%d,%d", n.Box[2], n.Box[3], n.Box[0], n.Box[1])
		}
		if n.Covered != "" {
			b.WriteString(" · covered by " + n.Covered)
		}
		if n.Selector != "" {
			xpaths[n.ID] = n.Selector
		}
	}
	return b.String(), xpaths
}

// FormatSnapshotTree filters a tree: by depth, by a substring or /regexp/, and
// optionally down to the lines that carry something.
//
// It is the same pass Client's CLI runs over the same text, so a tree filtered
// here matches one filtered there.
func FormatSnapshotTree(tree string, options SnapshotFormatOptions) string {
	lines := strings.Split(tree, "\n")

	if options.MaxDepth >= 0 {
		kept := make([]string, 0, len(lines))
		for _, line := range lines {
			if lineDepth(line) <= options.MaxDepth {
				kept = append(kept, line)
			}
		}
		lines = kept
	}
	if options.Filter != "" {
		lines = keepLinesWithAncestors(lines, matcher(options.Filter))
	}
	if options.Compact {
		compacted := keepLinesWithAncestors(lines, usefulLine)
		if len(compacted) > 0 {
			lines = compacted
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func lineDepth(line string) int {
	return (len(line) - len(strings.TrimLeft(line, " "))) / 2
}

var bracketedID = regexp.MustCompile(`\[\d+-\d+]`)

// usefulLine reports whether a line says something an agent can use.
func usefulLine(line string) bool {
	return bracketedID.MatchString(line) ||
		strings.Contains(line, ": ") ||
		regexp.MustCompile(`(?i)\b(button|link|textbox|checkbox|radio|combobox)\b`).MatchString(line)
}

// matcher builds a predicate from a substring or a /regexp/.
func matcher(pattern string) func(string) bool {
	if re := parseRegex(pattern); re != nil {
		return re.MatchString
	}
	needle := strings.ToLower(pattern)
	return func(line string) bool { return strings.Contains(strings.ToLower(line), needle) }
}

func parseRegex(pattern string) *regexp.Regexp {
	if len(pattern) < 2 || !strings.HasPrefix(pattern, "/") {
		return nil
	}
	last := strings.LastIndex(pattern, "/")
	if last == 0 {
		return nil
	}
	body := pattern[1:last]
	flags := pattern[last+1:]
	if flags != "" {
		body = "(?" + flags + ")" + body
	}
	re, err := regexp.Compile(body)
	if err != nil {
		return nil
	}
	return re
}

// keepLinesWithAncestors keeps the matching lines and the lines above them that
// they sit under, so a filtered tree still shows where each match lives.
func keepLinesWithAncestors(lines []string, keep func(string) bool) []string {
	kept := make([]bool, len(lines))
	for i, line := range lines {
		if !keep(line) {
			continue
		}
		kept[i] = true
		depth := lineDepth(line)
		for ancestor := i - 1; ancestor >= 0; ancestor-- {
			ancestorDepth := lineDepth(lines[ancestor])
			if ancestorDepth < depth {
				kept[ancestor] = true
				depth = ancestorDepth
				if ancestorDepth == 0 {
					break
				}
			}
		}
	}
	out := make([]string, 0, len(lines))
	for i, line := range lines {
		if kept[i] {
			out = append(out, line)
		}
	}
	return out
}

// cleanText strips what a page uses for spacing tricks and normalises the
// non-breaking spaces that make a name look identical but compare differently.
func cleanText(in string) string {
	var b strings.Builder
	prevSpace := false
	for _, r := range in {
		switch {
		case r >= 0xE000 && r <= 0xF8FF:
			continue
		case r == 0x00A0 || r == 0x202F || r == 0x2007 || r == 0xFEFF:
			if !prevSpace {
				b.WriteRune(' ')
				prevSpace = true
			}
			continue
		}
		b.WriteRune(r)
		prevSpace = r == ' '
	}
	return strings.TrimSpace(b.String())
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// contains reports whether a short flag list already has this flag.
func contains(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}
