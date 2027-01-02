package openwebhands

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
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
	// AgentNodes is the typed source for agent renderers; not a new wire field.
	AgentNodes     []contracts.TreeNode `json:"-"`
	AgentTruncated bool                 `json:"-"`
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
	// Context retains the complete matched semantic item or form, or up to 12 nearby lines when no such boundary exists.
	Context int
	// Compact drops the lines that carry nothing an agent can use.
	Compact bool
}

// CaptureOptions keeps filtering from losing a late match or its facts to the
// compact page-wide passive-text budget before the filter can see them.
func (o SnapshotFormatOptions) CaptureOptions(options *PageSnapshotOptions) *PageSnapshotOptions {
	var out PageSnapshotOptions
	if options != nil {
		out = *options
	}
	if o.Filter != "" {
		full := true
		out.Full = &full
	}
	return &out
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
	full := options != nil && options.Full != nil && *options.Full
	snap, err := p.browser.snapshot.AgentView(ctx, p.tab, full, selector)
	if err != nil {
		return nil, err
	}
	tree, refs := formatTree(snap.Tree)
	if snap.Truncated {
		tree += "\nnotice: some passive text omitted; use full=true for all text."
	}
	return &SnapshotResult{FormattedTree: tree, XPathMap: refs, AgentNodes: snap.Tree, AgentTruncated: snap.Truncated}, nil
}

// AwaitAgentSnapshot stops immediately on a browser navigation error instead of
// waiting for content that the error document cannot contain.
func (p *Page) AwaitAgentSnapshot(ctx context.Context, timeout time.Duration, capture func(context.Context) (*SnapshotResult, error), matches func(*SnapshotResult) bool) (*SnapshotResult, error) {
	if timeout <= 0 {
		return capture(ctx)
	}
	return AwaitSnapshot(ctx, timeout, func(c context.Context) (*SnapshotResult, error) {
		if u, err := p.URL(c); err == nil && strings.HasPrefix(u, "chrome-error:") {
			return nil, fmt.Errorf("navigation error: browser could not load the page; inspect the full snapshot")
		}
		return capture(c)
	}, matches)
}

// AwaitSnapshot polls only observations, never replays a browser action.
// The returned snapshot is the one that matched, preserving its reference map.
func AwaitSnapshot(ctx context.Context, timeout time.Duration, capture func(context.Context) (*SnapshotResult, error), matches func(*SnapshotResult) bool) (*SnapshotResult, error) {
	if timeout <= 0 {
		return capture(ctx)
	}
	bounded, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	interval := 300 * time.Millisecond
	for {
		result, err := capture(bounded)
		if err == nil && result != nil && matches(result) {
			return result, nil
		}
		if err != nil && bounded.Err() == nil && !strings.Contains(err.Error(), "document changed during snapshot") {
			return nil, err
		}
		if bounded.Err() != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, fmt.Errorf("%w: snapshot filter not observed within %s", ErrNoMatch, timeout)
		}
		timer := time.NewTimer(interval)
		interval = min(interval*2, 750*time.Millisecond)
		select {
		case <-bounded.Done():
			timer.Stop()
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, fmt.Errorf("%w: snapshot filter not observed within %s", ErrNoMatch, timeout)
		case <-timer.C:
		}
	}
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
		b.WriteString(nodeFacts(n, false))
		if n.Selector != "" {
			xpaths[n.ID] = n.Selector
		}
	}
	return b.String(), xpaths
}

// nodeFacts renders the same states, values and bounded hints for all views.
func nodeFacts(n contracts.TreeNode, quoteValue bool) string {
	var b strings.Builder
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
			if quoteValue {
				v = strconv.Quote(v)
			}
			b.WriteString(" = " + v)
		}
	}
	if len(n.Box) == 4 && (n.Box[2] > 0 || n.Box[3] > 0) {
		fmt.Fprintf(&b, " · %d×%d@%d,%d", n.Box[2], n.Box[3], n.Box[0], n.Box[1])
	}
	if n.Covered != "" {
		b.WriteString(" · covered by " + n.Covered)
	}

	if hint := cleanText(n.Hint); hint != "" {
		b.WriteString(" [hint=" + strconv.Quote(hint) + "]")
	}
	return b.String()
}

// AgentCLI renders directly from the typed perception result. Names with
// brackets, equal signs or quotes are page data, never parsed as state or IDs.
func (s *SnapshotResult) AgentCLI() string {
	var b strings.Builder
	for i, n := range s.AgentNodes {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(strings.Repeat("  ", maxInt(n.Depth, 0)))
		b.WriteString("- " + n.Role)
		if name := cleanText(n.Name); name != "" {
			b.WriteString(" " + strconv.Quote(name))
		}
		if n.ID != "" {
			id := n.ID
			if i := strings.LastIndex(id, "-"); i >= 0 {
				id = "e" + id[i+1:]
			}
			b.WriteString(" [ref=" + id + "]")
		}
		b.WriteString(nodeFacts(n, true))
	}
	if s.AgentTruncated {
		b.WriteString("\nnotice: some passive text omitted; use --full for all text.")
	}
	return b.String()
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
		if options.Context > 0 {
			lines = keepMatchContext(lines, matcher(options.Filter), min(options.Context, 12))
		} else {
			lines = keepLinesWithAncestors(lines, matcher(options.Filter))
		}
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

// AgentCLIRef matches a ref only after the role and optional complete quoted
// name. A literal [ref=e42] inside a page label is not an actual reference.
var AgentCLIRef = regexp.MustCompile(`^\s*- [a-zA-Z]+(?: "(?:[^"\\]|\\.)*")? \[ref=(e[0-9]+)\]`)
var agentDisabledOption = regexp.MustCompile(`^\s*- (?:radio|checkbox) "(?:[^"\\]|\\.)*" \[(?:[a-z=]+,)*disabled(?:,[a-z=]+)*\]`)
var agentNamedLine = regexp.MustCompile(`^\s*- [a-zA-Z]+ "`)
var usefulRole = regexp.MustCompile(`(?i)\b(button|link|textbox|checkbox|radio|combobox)\b`)

// usefulLine reports whether a line says something an agent can use.
func usefulLine(line string) bool {
	return bracketedID.MatchString(line) || AgentCLIRef.MatchString(line) || agentNamedLine.MatchString(line) ||
		strings.Contains(line, ": ") ||
		usefulRole.MatchString(line)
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

var snapshotSemanticRole = regexp.MustCompile(`^\s*(?:-\s+|\[\d+-\d+\]\s+)?(article|listitem|row|form|search|dialog|alertdialog|group|radiogroup|alert|status)(?:\s|:|$)`)

func keepMatchContext(lines []string, match func(string) bool, radius int) []string {
	// Preserve complete semantic units, not an arbitrary number of lines.
	// A nested purchase form belongs to its card, while a dialog is its own surface.
	group := make([]int, len(lines))
	noticeOwner := make([]int, len(lines))
	end := make([]int, len(lines))
	roles := make([]string, len(lines))
	stack := make([]int, 0, 16)
	for i, line := range lines {
		depth := lineDepth(line)
		for len(stack) > 0 && lineDepth(lines[stack[len(stack)-1]]) >= depth {
			end[stack[len(stack)-1]] = i
			stack = stack[:len(stack)-1]
		}
		if m := snapshotSemanticRole.FindStringSubmatch(line); len(m) > 0 {
			roles[i] = m[1]
			stack = append(stack, i)
		}
		group[i] = -1
		noticeOwner[i] = -1
		for j := len(stack) - 1; j >= 0; j-- {
			n := stack[j]
			switch roles[n] {
			case "status", "alert":
				if noticeOwner[i] < 0 {
					noticeOwner[i] = n
				}
			case "alertdialog", "dialog":
				group[i] = n
				j = -1
			case "article", "listitem", "row":
				group[i] = n
				j = -1
			case "form", "search", "group", "radiogroup":
				if group[i] < 0 {
					group[i] = n
				}
			}
		}
	}
	for _, i := range stack {
		end[i] = len(lines)
	}
	selected := make([]bool, len(lines))
	matched := false
	for i, line := range lines {
		if !match(line) {
			continue
		}
		matched = true
		left, right := max(0, i-radius), min(len(lines), i+radius+1)
		if g := group[i]; g >= 0 {
			left, right = g, end[g]
		} else if n := noticeOwner[i]; n >= 0 {
			left, right = n, end[n]
		}
		for j := left; j < right; j++ {
			selected[j] = true
		}
	}
	// A global alert, status or visible dialog can change the next safe action.
	// Don't count it as a filter match or mix notices from unrelated product cards.
	if matched {
		for i, role := range roles {
			if role == "dialog" || role == "alertdialog" || ((role == "status" || role == "alert") && group[i] < 0 && hasStatusEvidence(lines[i], end[i]-i)) {
				for j := i; j < end[i]; j++ {
					selected[j] = true
				}
			}
			if strings.HasPrefix(strings.TrimSpace(lines[i]), "notice:") {
				selected[i] = true
			}
		}
	}
	i := 0
	return keepLinesWithAncestors(lines, func(string) bool {
		keep := selected[i]
		i++
		return keep
	})
}

// Empty live regions are common placeholders, not useful evidence.
func hasStatusEvidence(line string, size int) bool {
	if size > 1 {
		return true
	}
	m := snapshotSemanticRole.FindStringSubmatchIndex(line)
	return len(m) >= 4 && strings.TrimSpace(strings.TrimLeft(line[m[3]:], " :")) != ""
}

// keepLinesWithAncestors keeps the matching lines and the lines above them that
// they sit under, so a filtered tree still shows where each match lives.
func keepLinesWithAncestors(lines []string, keep func(string) bool) []string {
	// Maintain the nearest preceding shallower line. Propagate selection to
	// parents once, avoiding a backwards scan for every ref in a large tree.
	parent := make([]int, len(lines))
	kept := make([]bool, len(lines))
	stack := make([]int, 0, 32)
	for i, line := range lines {
		depth := lineDepth(line)
		for len(stack) > 0 && lineDepth(lines[stack[len(stack)-1]]) >= depth {
			stack = stack[:len(stack)-1]
		}
		parent[i] = -1
		if len(stack) > 0 {
			parent[i] = stack[len(stack)-1]
		}
		stack = append(stack, i)
		kept[i] = keep(line)
	}
	for i := len(lines) - 1; i >= 0; i-- {
		if kept[i] && parent[i] >= 0 {
			kept[parent[i]] = true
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

// FilterAgentInteractive preserves actionable references and headings with
// their ancestor context. Quoted names containing fake refs are not actions.
func FilterAgentInteractive(tree string) string {
	lines := strings.Split(tree, "\n")
	lines = keepLinesWithAncestors(lines, func(line string) bool {
		t := strings.TrimSpace(line)
		return AgentCLIRef.MatchString(line) || agentDisabledOption.MatchString(line) || strings.HasPrefix(t, "- heading ") || strings.HasPrefix(t, "notice:")
	})
	return strings.TrimSpace(strings.Join(lines, "\n"))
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
