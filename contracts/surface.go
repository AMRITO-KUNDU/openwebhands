package contracts

import "context"

// The agent surface: a page as a list of things you can do to it.
//
// This is the shape Client's callers already know, and it is deliberately
// narrow. An Action is a selector, a description, a method and its arguments —
// nothing else. The selector is an absolute XPath, because that is the one
// locator that survives being handed to another process and replayed later; the
// description is what a model reads to choose between two similar elements; the
// method is the verb the page will actually respond to.
//
// There is no handle registry and no page state kept between calls. An Action is
// a value a caller can store, log, send over a wire, and replay tomorrow — which
// is the whole point of putting the selector in the result rather than an opaque
// reference only this process can resolve.

// Action is one thing that can be done to a page.
// The field order is Client's generated model, so a caller diffing raw JSON
// against theirs sees the same bytes.
type Action struct {
	// Arguments are the method's operands, in order.
	Arguments []string `json:"arguments,omitempty"`
	// Description is what a person would call the element: `button "Sign in"`.
	Description string `json:"description"`
	// Method is the verb: click, fill, type, select, press, hover, drag, check,
	// upload, scroll or goto.
	Method string `json:"method,omitempty"`
	// Selector is a CSS selector or an absolute XPath to the element.
	Selector string `json:"selector"`
}

// SnapshotElement is one node a snapshot kept: what it is, what it says, and
// what can be done to it. Actions are derived from these, so a caller that wants
// to reason about the page rather than act on it reads Elements instead.
type SnapshotElement struct {
	Selector    string   `json:"selector"`
	Role        string   `json:"role,omitempty"`
	Tag         string   `json:"tag,omitempty"`
	Type        string   `json:"type,omitempty"`
	Name        string   `json:"name,omitempty"`
	Value       string   `json:"value,omitempty"`
	Description string   `json:"description,omitempty"`
	Methods     []string `json:"methods,omitempty"`
	Disabled    bool     `json:"disabled,omitempty"`
	Checked     bool     `json:"checked,omitempty"`
}

// Snapshot is one look at a page: where it is, what it says, and what can be
// done to it.
type Snapshot struct {
	URL      string            `json:"url"`
	Title    string            `json:"title"`
	Text     string            `json:"text,omitempty"`
	Elements []SnapshotElement `json:"elements,omitempty"`
	Actions  []Action          `json:"actions,omitempty"`
	// Tree is the page as a screen reader would read it, in document order and
	// indented by depth. Actions are the nodes of it that can be acted on.
	Tree []TreeNode `json:"tree,omitempty"`
	// Frames and Shadows are how many iframes and open shadow roots the snapshot
	// saw. A snapshotter uses them to decide whether a deeper scan is worth it.
	Frames  int `json:"frames,omitempty"`
	Shadows int `json:"shadows,omitempty"`
	// Truncated reports that the page held more elements than the cap allowed.
	// It is stated rather than implied: a caller that silently received the
	// first 400 controls would think it had seen the whole page.
	Truncated bool `json:"truncated,omitempty"`
}

// TreeNode is one line of the page tree: the shape Client's snapshot prints,
// which is what an agent reads the page with.
//
// ID is "<frame>-<index>", the bracketed identifier a caller passes back to act
// on the node; Selector is what that id resolves to, so the two never disagree.
type TreeNode struct {
	ID       string `json:"id"`
	Role     string `json:"role"`
	Name     string `json:"name,omitempty"`
	Depth    int    `json:"depth"`
	Selector string `json:"selector,omitempty"`
	Checked  bool   `json:"checked,omitempty"`
	Selected bool   `json:"selected,omitempty"`
	Disabled bool   `json:"disabled,omitempty"`
	// Value is what the control currently holds.
	Value string `json:"value,omitempty"`
	// Box is where the node is on the page: x, y, width, height.
	Box []int `json:"box,omitempty"`
	// Covered names what is on top of the node, or "off-screen". Empty is clear.
	Covered string `json:"covered,omitempty"`
	// State is a short list: checked, expanded, required, readonly, invalid, focused.
	State string `json:"state,omitempty"`
	// Hint is bounded visible/contextual evidence, never a locator or an accessible name.
	Hint string `json:"hint,omitempty"`
}

// SnapshotOptions narrows a look at a page.
type SnapshotOptions struct {
	// Root scopes the snapshot to one subtree, as an XPath. Empty is the page.
	Root string
	// Ignore drops subtrees before the walk, as XPath selectors.
	Ignore []string
	// Max caps how many elements are kept. Zero means the driver's default.
	Max int
	// Full keeps everything: no element cap, no tree cap, no name truncation and
	// no text cut. A caller asking for the whole page gets the whole page.
	Full bool
}

// Snapshotter turns a tab into a Snapshot. It is the only place that knows how
// a page becomes a list of actions, so a different strategy is a different
// plugin rather than a flag threaded through everything.
type Snapshotter interface {
	Snapshot(ctx context.Context, tab Tab, opts SnapshotOptions) (Snapshot, error)
}

// Runner performs one Action. It returns a one-line account of what happened,
// which is what a caller sees in ActResult.Message.
type Runner interface {
	Run(ctx context.Context, tab Tab, a Action) (string, error)
}

// AgentSnapshotter provides an accessibility-first snapshot with live node identities.
type AgentSnapshotter interface {
	AgentSnapshot(context.Context, bool) (Snapshot, error)
}

// PerceptionPlugin is the replaceable snapshot provider. The structured SDK
// output and the live agent tree have different wire contracts, but transports
// never choose their own implementation.
type PerceptionPlugin interface {
	Snapshotter
	AgentView(context.Context, Tab, bool, string) (Snapshot, error)
}
