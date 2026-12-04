package mapper

import (
	"context"
	"encoding/json"
)

// The shapes Chrome returns: the accessibility tree, the DOM snapshot that says
// what a script has actually done, and the fused view of the two.
//
// The tree says what the page declares. The snapshot says what is true now — an
// input a framework filled, a node the browser considers clickable, what is
// painted over what. Look reads both.

// The accessibility tree, with the structure a person perceives: what is inside
// what, in reading order, and each element's state.
type axFullNode struct {
	NodeID      string       `json:"nodeId"`
	Ignored     bool         `json:"ignored"`
	Role        axValue      `json:"role"`
	Name        axValue      `json:"name"`
	Value       axValue      `json:"value"`
	Description axValue      `json:"description"`
	ChildIds    []string     `json:"childIds"`
	ParentId    string       `json:"parentId"`
	Properties  []axProperty `json:"properties"`
	// BackendDOMNodeId is the DOM node this accessibility node describes. It is
	// the join key between the accessibility tree and a DOM snapshot, which is
	// the only source that knows what a script has put in a field.
	BackendDOMNodeId int `json:"backendDOMNodeId"`
}

type axProperty struct {
	Name  string  `json:"name"`
	Value axValue `json:"value"`
}

type axFullResponse struct {
	Nodes []axFullNode `json:"nodes"`
}

// --- live DOM state ---------------------------------------------------------
//
// The accessibility tree describes what a page *declares*. It does not know what
// a script has done since: React and Angular set input.value without touching the
// attribute, so a filled field reads as empty to anything that only consults the
// tree. It also does not know which nodes the browser actually considers
// clickable, or what is painted on top of what.
//
// DOMSnapshot.captureSnapshot knows all three. It is fused in here as a second
// source rather than a replacement: the tree still carries the roles and names a
// person would use, and the snapshot supplies the live facts.

type domSnapshot struct {
	// Every "rare" value below is an index into this table, not the text.
	Strings   []string `json:"strings"`
	Documents []struct {
		Nodes struct {
			BackendNodeId []int      `json:"backendNodeId"`
			InputValue    rareString `json:"inputValue"`
			InputChecked  rareFlags  `json:"inputChecked"`
			IsClickable   rareFlags  `json:"isClickable"`
			// Flat [name, value, name, value, ...] as string indices, one list per
			// node. Read only to recognise a field whose value must not be kept.
			Attributes [][]int `json:"attributes"`
		} `json:"nodes"`
		Layout struct {
			NodeIndex   []int `json:"nodeIndex"`
			PaintOrders []int `json:"paintOrders"`
			// Bounds is [x, y, width, height] per node, parallel to NodeIndex.
			Bounds [][]float64 `json:"bounds"`
			// ComputedStyles is {name, value} objects per node — not indices into
			// the string table, which is how the other rare data is carried.
			ComputedStyles [][]struct {
				Name  string `json:"name"`
				Value string `json:"value"`
			} `json:"computedStyles"`
		} `json:"layout"`
	} `json:"documents"`
}

// CDP returns these as sparse parallel arrays: index[i] names a position in the
// node list, value[i] carries that node's data. Absent entries are simply not
// present, which is why both are needed together.
//
// rareString is the trap: its Value entries are indices into domSnapshot.Strings,
// not the text. Reading them as strings fails to parse and — because a snapshot is
// allowed to fail quietly — turns the whole fusion into a silent no-op.
type rareString struct {
	Index []int `json:"index"`
	Value []int `json:"value"`
}

// rareFlags is CDP's RareBooleanData, and it has NO value array: the node indices
// it lists are exactly the ones where the flag is true. Assuming a parallel value
// array — the shape the sibling rareString uses — silently yields nothing.
type rareFlags struct {
	Index []int `json:"index"`
}

// liveState is what only a snapshot knows, keyed by backend node id.
type liveState struct {
	value     map[int]string
	checked   map[int]bool
	clickable map[int]bool
	// secretValues holds the exact strings a sensitive field contained. They are
	// matched by value rather than by node id on purpose: the accessibility tree
	// and the snapshot do not always agree on a node's id, so an id-keyed check
	// silently misses — and a check that silently misses is not a check.
	secretValues map[string]bool
	paint        map[int]int
	// bounds is each node's box, so the mapper can tell what is on top of what
	// rather than only what is painted in what order.
	bounds map[int][4]float64
	// propagating marks the controls a person aims at, whose own box is the
	// target — the label or icon inside a button is not a second thing to click.
	propagating map[int]bool
	// opaque marks the nodes that actually hide what is behind them: a background
	// with real alpha and an opacity that has not been turned down.
	opaque map[int]bool
}


// liveSnapshot reads the DOM snapshot, and degrades to nothing if it fails: a
// page described from the accessibility tree alone is still a page described,
// and perception must not fail because a second opinion was unavailable.
// cdpCaller is a driver that can run one raw CDP command. The snapshot and the
// accessibility tree are commands rather than page verbs, so the mapper asks for
// them directly instead of widening contracts.Tab with two driver-shaped methods.
type cdpCaller interface {
	CallCDP(ctx context.Context, method string, params map[string]any) (json.RawMessage, error)
}

// changeNotifier is a driver that can say whether the page moved since the last
// time it was asked. The probe writes attributes, so the counter is re-baselined
// after a look; a driver without one simply pays for a re-scan.
type changeNotifier interface {
	PageChanged(ctx context.Context) (bool, error)
}


// attrEquals reports whether a node's attributes hold name=value.

// isOpaque reports whether a background and opacity actually hide what is behind.
//
// A background with no alpha, or an alpha near zero, is paint that means nothing;
// an opacity below 0.8 lets what is under it show through. browser-use draws the
// same line (paint_order.py:208-217).

// formRoles are the roles that stay a target in their own right even when they
// sit inside a control — a text box inside a form, a checkbox inside a row. They
// are things a person types in or toggles, not decoration on a button.
var formRoles = map[string]bool{
	"textbox": true, "searchbox": true, "spinbutton": true, "slider": true,
	"combobox": true, "listbox": true, "option": true, "checkbox": true,
	"radio": true, "switch": true, "menuitemcheckbox": true, "menuitemradio": true,
	"textfield": true, "file": true,
}

// contained reports whether an element sits almost entirely inside a control.
//
// A button's own box is what a person aims at; the label or icon inside it is the
// same target, not a second one. browser-use drops a descendant at least 99%
// inside a propagating ancestor, keeping form elements, named controls and
// anything with its own handler (serializer.py:772-923). The caller decides what
// counts as a control and marks it; this only does the geometry.

// occluded reports whether something painted on top of an element covers it.
//
// A person cannot click what is behind a modal, and neither can we — so offering
// it is offering a thing that will fail. The test is one coverer, not a union of
// several: summing overlaps double-counts and would drop elements only partly
// behind things, and hiding something a person CAN reach is a worse error than
// listing something they cannot.
//
// What this cannot see is a transparent coverer — a decorative layer would read
// as an obstruction. That needs the computed background and opacity, which the
// snapshot is not asked for yet.

// sensitiveAttrs reports whether a node's attributes mark it as a field whose
// value must not be recorded. The names are the ones that actually carry
// secrets: a password box, a file picker, a hidden field (which is where
// tokens and ids live), a payment-card number, and a one-time code.
//
// The check is deliberately on the attribute, not on the value: a value-based
// test would only catch a secret after it had already been read.

// Look returns the page the way a person would describe it: the structure in
// reading order, what each element is, what state it is in, and what it will do.
//
// This is the perception surface. One call answers "what is this page, and what
// is where" — so an agent does not have to run several commands, and does not
// have to hold a ref in its head between them. Refs are still emitted, because a
// caller may want them, but nothing here requires one.
