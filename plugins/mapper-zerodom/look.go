package mapper

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"openwebhands/contracts"
)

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

func newLiveState() liveState {
	return liveState{
		value:        map[int]string{},
		checked:      map[int]bool{},
		clickable:    map[int]bool{},
		secretValues: map[string]bool{},
		paint:        map[int]int{},
		bounds:       map[int][4]float64{},
		opaque:       map[int]bool{},
		propagating:  map[int]bool{},
	}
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

func (m *ZeroDOMMapper) liveSnapshot(ctx context.Context, lt cdpCaller, changed func()) liveState {
	ls := newLiveState()

	// Mark the elements a person could click that the tree cannot tell us about.
	//
	// Chrome's own isClickable flag misses the two commonest interactive things on
	// a modern page: an element whose only interactivity is CSS (a hover menu, a
	// styled card), and an element whose only handler is a framework listener with
	// no role, no href and no onclick attribute. A person sees a pointer cursor and
	// a thing that responds; the tree sees a generic div.
	//
	// The mark is an attribute rather than a returned list, because the snapshot is
	// keyed by node and an attribute travels with the node. Reading a list of
	// elements back would mean resolving each one to a node id — three CDP calls and
	// a describeNode per element — to learn something one attribute already says.
	// getEventListeners is the debugger API, which is why this asks for the command
	// line API; without it the probe degrades to the cursor alone.
	liveProbe := `(() => {
  let n = 0;
  const listeners = (e) => {
    try {
      if (typeof getEventListeners !== 'function') return false;
      const l = getEventListeners(e);
      // mouseover and mouseenter are here because a menu that opens on hover is
      // interactive, and a hover trigger often carries no click handler at all.
      // mousemove is deliberately absent: it fires on everything and would mark
      // the whole page.
      return !!((l.click && l.click.length) || (l.mousedown && l.mousedown.length) ||
                (l.pointerdown && l.pointerdown.length) || (l.mouseup && l.mouseup.length) ||
                (l.mouseover && l.mouseover.length) || (l.mouseenter && l.mouseenter.length));
    } catch (err) { return false; }
  };
  for (const e of document.querySelectorAll('*')) {
    if (n > 4000) break;
    let live = false;
    try { live = getComputedStyle(e).cursor === 'pointer'; } catch (err) {}
    if (!live) live = listeners(e);
    if (live) { e.setAttribute('data-owh-live', '1'); n++; }
  }
  return n;
})()`
	_, _ = lt.CallCDP(ctx, "Runtime.evaluate", map[string]any{
		"expression": liveProbe, "includeCommandLineAPI": true, "returnByValue": true,
	})
	// The probe writes attributes, which is a mutation — so the change counter is
	// re-baselined here. Without this every look would look like a change to the
	// action that follows it, and the delta gate would never skip anything.
	if changed != nil {
		defer changed()
	}

	raw, err := lt.CallCDP(ctx, "DOMSnapshot.captureSnapshot", map[string]any{
		// Asked for so an obstruction can be told from decoration. Paint over a
		// button is not always a cover: an inert translucent sheet means nothing
		// and the button under it is still what a caller meant. Without these two
		// the mapper reads rgba(0,0,0,0.02) as a wall.
		"computedStyles":    []string{"background-color", "opacity"},
		"includePaintOrder": true,
	})
	if err != nil {
		return ls
	}
	var snap domSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return ls
	}

	for _, doc := range snap.Documents {
		ids := doc.Nodes.BackendNodeId
		at := func(i int) (int, bool) {
			if i < 0 || i >= len(ids) {
				return 0, false
			}
			return ids[i], true
		}
		for j, idx := range doc.Nodes.InputValue.Index {
			if j >= len(doc.Nodes.InputValue.Value) {
				continue
			}
			si := doc.Nodes.InputValue.Value[j]
			if si < 0 || si >= len(snap.Strings) {
				continue
			}
			id, ok := at(idx)
			if !ok {
				continue
			}
			// A secret is never carried, whatever else the page shows. A password,
			// a card number and a one-time code are the three things a model must
			// not be able to read out of a page it was pointed at, because page
			// content is untrusted input and the value is right there in it.
			// idx, not j: these rare arrays are sparse, so j counts entries
			// while idx is the node's position — and attributes are indexed by
			// position. Using j here read a different node's attributes.
			if idx >= 0 && idx < len(doc.Nodes.Attributes) && sensitiveAttrs(doc.Nodes.Attributes[idx], snap.Strings) {
				if snap.Strings[si] != "" {
					ls.secretValues[snap.Strings[si]] = true
				}
				continue
			}
			if snap.Strings[si] != "" {
				ls.value[id] = snap.Strings[si]
			}
		}
		// Listed means true — there is no value array to consult.
		for _, idx := range doc.Nodes.InputChecked.Index {
			if id, ok := at(idx); ok {
				ls.checked[id] = true
			}
		}
		for _, idx := range doc.Nodes.IsClickable.Index {
			if id, ok := at(idx); ok {
				ls.clickable[id] = true
			}
		}
		// Anything the live probe marked is interactive too, whatever its role says.
		// The index here is the node's POSITION, not its place in a sparse list —
		// the same distinction that made an earlier version of this silently read a
		// different node's attributes.
		for idx, id := range ids {
			if idx >= len(doc.Nodes.Attributes) {
				break
			}
			if attrEquals(doc.Nodes.Attributes[idx], snap.Strings, "data-owh-live", "1") {
				ls.clickable[id] = true
			}
		}
		for k, ni := range doc.Layout.NodeIndex {
			id, ok := at(ni)
			if !ok {
				continue
			}
			if k < len(doc.Layout.PaintOrders) {
				ls.paint[id] = doc.Layout.PaintOrders[k]
			}
			if k < len(doc.Layout.Bounds) && len(doc.Layout.Bounds[k]) >= 4 {
				b := doc.Layout.Bounds[k]
				ls.bounds[id] = [4]float64{b[0], b[1], b[2], b[3]}
			}
			if k < len(doc.Layout.ComputedStyles) {
				bg, op := "", ""
				for _, st := range doc.Layout.ComputedStyles[k] {
					switch st.Name {
					case "background-color":
						bg = st.Value
					case "opacity":
						op = st.Value
					}
				}
				ls.opaque[id] = isOpaque(bg, op)
			}
		}
	}
	return ls
}

// attrEquals reports whether a node's attributes hold name=value.
func attrEquals(attrs []int, table []string, name, value string) bool {
	for i := 0; i+1 < len(attrs); i += 2 {
		n, v := attrs[i], attrs[i+1]
		if n < 0 || n >= len(table) || v < 0 || v >= len(table) {
			continue
		}
		if table[n] == name && table[v] == value {
			return true
		}
	}
	return false
}

// isOpaque reports whether a background and opacity actually hide what is behind.
//
// A background with no alpha, or an alpha near zero, is paint that means nothing;
// an opacity below 0.8 lets what is under it show through. browser-use draws the
// same line (paint_order.py:208-217).
func isOpaque(background, opacity string) bool {
	if opacity != "" {
		if v, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(opacity), "%"), 64); err == nil {
			if strings.HasSuffix(strings.TrimSpace(opacity), "%") {
				v /= 100
			}
			if v < 0.8 {
				return false
			}
		}
	}
	b := strings.TrimSpace(background)
	if b == "" || b == "transparent" {
		return false
	}
	// rgb(...) is fully opaque; rgba(...) carries the alpha as its fourth value.
	if strings.HasPrefix(b, "rgba(") {
		inner := strings.TrimSuffix(strings.TrimPrefix(b, "rgba("), ")")
		parts := strings.Split(inner, ",")
		if len(parts) < 4 {
			return false
		}
		a, err := strconv.ParseFloat(strings.TrimSpace(parts[3]), 64)
		if err != nil || a <= 0.5 {
			return false
		}
		return true
	}
	if strings.HasPrefix(b, "rgb(") {
		return true
	}
	// A colour keyword or a hex value is opaque unless it is "transparent".
	return true
}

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
func (ls liveState) contained(id int) bool {
	b, ok := ls.bounds[id]
	if !ok || b[2] < 8 || b[3] < 8 {
		return false
	}
	area := b[2] * b[3]
	for other := range ls.propagating {
		if other == id {
			continue
		}
		ob, ok := ls.bounds[other]
		if !ok || ob[2] < 8 || ob[3] < 8 {
			continue
		}
		x1 := math.Max(b[0], ob[0])
		y1 := math.Max(b[1], ob[1])
		x2 := math.Min(b[0]+b[2], ob[0]+ob[2])
		y2 := math.Min(b[1]+b[3], ob[1]+ob[3])
		if x2 <= x1 || y2 <= y1 {
			continue
		}
		if (x2-x1)*(y2-y1) >= area*0.99 {
			return true
		}
	}
	return false
}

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
func (ls liveState) occluded(id int) bool {
	b, ok := ls.bounds[id]
	if !ok || b[2] < 8 || b[3] < 8 {
		return false
	}
	pi, ok := ls.paint[id]
	if !ok {
		return false
	}
	area := b[2] * b[3]
	for other, ob := range ls.bounds {
		if other == id || ob[2] < 8 || ob[3] < 8 {
			continue
		}
		po, ok := ls.paint[other]
		if !ok || po <= pi {
			continue // painted before it: underneath
		}
		if !ls.opaque[other] {
			continue // paint that hides nothing is not a cover
		}
		x1 := math.Max(b[0], ob[0])
		y1 := math.Max(b[1], ob[1])
		x2 := math.Min(b[0]+b[2], ob[0]+ob[2])
		y2 := math.Min(b[1]+b[3], ob[1]+ob[3])
		if x2 <= x1 || y2 <= y1 {
			continue
		}
		if (x2-x1)*(y2-y1) >= area*0.99 {
			return true
		}
	}
	return false
}

// sensitiveAttrs reports whether a node's attributes mark it as a field whose
// value must not be recorded. The names are the ones that actually carry
// secrets: a password box, a file picker, a hidden field (which is where
// tokens and ids live), a payment-card number, and a one-time code.
//
// The check is deliberately on the attribute, not on the value: a value-based
// test would only catch a secret after it had already been read.
func sensitiveAttrs(attrs []int, table []string) bool {
	const (
		attrType         = "type"
		attrAutocomplete = "autocomplete"
	)
	for i := 0; i+1 < len(attrs); i += 2 {
		name, val := attrs[i], attrs[i+1]
		if name < 0 || name >= len(table) || val < 0 || val >= len(table) {
			continue
		}
		switch table[name] {
		case attrType:
			switch table[val] {
			case "password", "file", "hidden":
				return true
			}
		case attrAutocomplete:
			v := table[val]
			if strings.HasPrefix(v, "cc-") || v == "one-time-code" {
				return true
			}
		}
	}
	return false
}

// Look returns the page the way a person would describe it: the structure in
// reading order, what each element is, what state it is in, and what it will do.
//
// This is the perception surface. One call answers "what is this page, and what
// is where" — so an agent does not have to run several commands, and does not
// have to hold a ref in its head between them. Refs are still emitted, because a
// caller may want them, but nothing here requires one.
func (m *ZeroDOMMapper) Look(ctx context.Context, tab contracts.Tab) (contracts.PageView, error) {
	lt, ok := tab.(cdpCaller)
	if !ok {
		return contracts.PageView{}, fmt.Errorf("this browser driver cannot take a page snapshot")
	}
	if err := tab.Ensure(ctx); err != nil {
		return contracts.PageView{}, err
	}
	// A fresh navigation can expose its final URL before its document and
	// accessibility tree are ready. Wait boundedly for the document to finish so
	// the first observation does not mistake a partial page for an empty one.
	//
	// A blank initial tab needs the same wait because its URL may arrive later.
	initialURL, _ := tab.URL(ctx)
	freshPage := initialURL == "" || initialURL != m.lastURL
	ready := false
	if freshPage {
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if st, err := tab.Eval(ctx, "document.readyState"); err == nil &&
				strings.Contains(st, "complete") {
				ready = true
				break
			}
			select {
			case <-ctx.Done():
				return contracts.PageView{}, ctx.Err()
			case <-time.After(150 * time.Millisecond):
			}
		}
	}
	pageURL, _ := tab.URL(ctx)
	freshPage = m.syncPage(pageURL) || freshPage

	var resp axFullResponse
	settle := time.Now().Add(3 * time.Second)
	for {
		raw, err := lt.CallCDP(ctx, "Accessibility.getFullAXTree", map[string]any{})
		if err != nil {
			return contracts.PageView{}, fmt.Errorf("accessibility tree: %w", err)
		}
		resp = axFullResponse{}
		if err := json.Unmarshal(raw, &resp); err != nil {
			return contracts.PageView{}, fmt.Errorf("parsing accessibility tree: %w", err)
		}
		// One more safety net for pages that keep the document loading while
		// rendering useful content: prefer a complete document, but return the
		// best bounded snapshot instead of rejecting a streaming page.
		if !freshPage || len(resp.Nodes) >= 3 && ready || time.Now().After(settle) {
			break
		}
		select {
		case <-ctx.Done():
			return contracts.PageView{}, ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}

	byID := make(map[string]axFullNode, len(resp.Nodes))
	for _, n := range resp.Nodes {
		byID[n.NodeID] = n
	}

	// The tree says what the page declares; the snapshot says what is true now.
	var changed func()
	if cn, ok := tab.(changeNotifier); ok {
		changed = func() { _, _ = cn.PageChanged(ctx) }
	}
	ls := m.liveSnapshot(ctx, lt, changed)

	// The controls a person aims at. Marked before the walk so the geometry test
	// can ask whether a node is inside one of them.
	for _, n := range resp.Nodes {
		switch asString(n.Role.Value) {
		case "button", "link", "menuitem", "tab", "combobox", "checkbox", "radio", "switch":
			ls.propagating[n.BackendDOMNodeId] = true
		}
	}

	m.reset()
	var sb strings.Builder
	var lines []outlineLine
	var targets []contracts.Element
	var nodes []contracts.Element
	title := ""

	// The root is the node nothing points at; fall back to the first node.
	root := ""
	for _, n := range resp.Nodes {
		if n.ParentId == "" {
			root = n.NodeID
			break
		}
	}
	if root == "" && len(resp.Nodes) > 0 {
		root = resp.Nodes[0].NodeID
	}

	// A list of four hundred navigation links is not four hundred pieces of
	// information, it is one piece repeated: the shape is "a long list of links".
	// Printing the first few and counting the rest keeps the outline affordable
	// while losing nothing findable — `find` still reaches every element.
	const maxSiblings = 12

	var walk func(id string, depth int, ctxName, parentName string, outline bool) bool
	walk = func(id string, depth int, ctxName, parentName string, outline bool) bool {
		n, ok := byID[id]
		if !ok {
			return false
		}
		role := asString(n.Role.Value)
		name := asString(n.Name.Value)
		if role == "link" {
			// Card links often expose the heading plus summary, URL and metadata as
			// one huge name. Use the visible child heading as the concise target label
			// when it is clearly part of that link; the underlying locator remains the
			// same link and the full text remains available in the page reading flow.
			if heading := linkHeadingLabel(n, byID); heading != "" {
				name = heading
			}
		}
		value := asString(n.Value.Value)

		// A script can put text in a field without the tree noticing. The
		// snapshot is the only source that sees it, and reporting a filled field
		// as empty is not a cosmetic error — it makes a form look untouched.
		if live, ok := ls.value[n.BackendDOMNodeId]; ok {
			value = live
		}
		// A secret is blanked here as well as at capture, because the value can
		// also arrive on the accessibility node. One path covered is not covered.
		if ls.secretValues[value] {
			value = ""
		}
		// A field's value is also carried by the text node inside it, which is a
		// separate node with its own name. Blanking only the field leaves the
		// secret sitting in the text child — which is where a card number was
		// still being read from after the field itself had been cleared.
		if name != "" && ls.secretValues[name] {
			name = ""
		}

		// Skip what a person does not perceive: ignored nodes, layout boxes,
		// and the raw text runs inside a named element.
		clickable := ls.clickable[n.BackendDOMNodeId]

		// The page title lives on the root, and the header line already prints it,
		// so the root is not repeated as a line of its own.
		if role == "RootWebArea" || role == "WebArea" {
			title = name
		}

		skip := n.Ignored || role == "" || role == "generic" || role == "none" ||
			role == "RootWebArea" || role == "WebArea" || role == "InlineTextBox" ||
			role == "LineBreak" || role == "ListMarker" || role == "StaticText" && name == ""

		// The browser says this responds to a click. That outranks a role we do
		// not model — an unlabelled <div onclick> is invisible to role-based
		// perception, and it is exactly the kind of control a person uses.
		if clickable {
			skip = false
			if name == "" {
				// Its label is the text inside it.
				for _, cid := range n.ChildIds {
					if c, ok := byID[cid]; ok && asString(c.Role.Value) == "StaticText" {
						if t := asString(c.Name.Value); t != "" {
							name = t
							break
						}
					}
				}
			}
			if value == "" {
				value = asString(n.Description.Value)
			}
		}

		// A text run whose words are already in its parent's accessible name is
		// not information, it is the same words twice. On a real page this is the
		// difference between an outline an agent can afford and one it cannot:
		// Wikipedia went from 155 KB to a fraction of that once the duplicate text
		// runs stopped being printed.
		if !skip && role == "StaticText" && name != "" && parentName != "" && strings.Contains(parentName, name) {
			return false
		}

		// A named landmark becomes the context for everything inside it, which is
		// how a person tells two identical elements apart.
		if name != "" {
			switch role {
			case "form", "region", "navigation", "dialog", "main", "search", "banner", "complementary":
				ctxName = squeeze(name)
			case "heading":
				// A heading labels what follows it, so it becomes the context for
				// the fields beneath — "the Submit under Newsletter".
				if ctxName == "" {
					ctxName = squeeze(name)
				}
			}
		}

		printed := false
		hasContent := false
		if !skip {
			hasContent = true
			interactive := interactiveRoles[role] || clickable
			// Something is painted on top of it: a person cannot reach it, so it is
			// not offered. This is the modal case — the page beneath a dialog is
			// still in the tree and still looks actionable.
			if interactive && ls.occluded(n.BackendDOMNodeId) {
				return outline
			}

			// Build the object first, then print it. The two must not drift: a
			// caller reading fields and a caller reading text are looking at the
			// same page, and the text used to know things the object did not.
			state := stateOf(n)
			action := affordance(role, n)
			node := contracts.Element{
				Role: role, Name: name, Value: value, Depth: depth,
				Action: action,
			}
			// Only carry context when there is one. An empty map on every node is
			// noise a caller has to skip past, and it is most of them.
			if ctxName != "" {
				node.Attrs = map[string]string{"context": ctxName}
			}
			if state != "" {
				node.State = strings.Split(state, ", ")
			}

			if interactive {
				ident := m.axIdent(role, name)
				h := m.refFor(ident)
				m.HandleMap[h] = ident
				node.Handle = h
				targets = append(targets, node)
			}
			// The outline deliberately compresses long sibling lists, but the native
			// target index must not inherit that presentation limit. Walk omitted
			// siblings with outline=false so their controls still appear in Targets.
			if outline {
				printed = true
				indent := strings.Repeat(" ", depth)
				var lb strings.Builder
				if interactive {
					fmt.Fprintf(&lb, "%s[%s] %s", indent, node.Handle, describe(role, name, value))
				} else {
					lb.WriteString(indent + describe(role, name, value))
				}
				nodes = append(nodes, node)
				if state != "" {
					lb.WriteString(" (" + state + ")")
				}
				if action != "" {
					lb.WriteString("  -> " + action)
				}
				lb.WriteString("\n")
				sb.WriteString(lb.String())
				// Kept beside the text so a page too large to send whole can be cut
				// down to its spine rather than truncated at an arbitrary line.
				lines = append(lines, outlineLine{text: lb.String(), important: interactive || spineRoles[role]})
			}
		}

		// Children always walk, even under a skipped box, so nothing is lost.
		kids := append([]string(nil), n.ChildIds...)
		sort.SliceStable(kids, func(i, j int) bool {
			pi, iok := ls.paint[byID[kids[i]].BackendDOMNodeId]
			pj, jok := ls.paint[byID[kids[j]].BackendDOMNodeId]
			switch {
			case iok && jok:
				return pi < pj
			case iok:
				return true // painted before something never painted
			case jok:
				return false
			}
			return kids[i] < kids[j] // deterministic fallback
		})
		// Indentation should describe the structure the caller can see, not the
		// raw tree: incrementing on every node — including the hundreds of
		// wrappers nobody prints — produced an average of 24 leading spaces a
		// line, which was 43% of the whole output.
		nextDepth := depth
		if printed {
			nextDepth = depth + 1
		}
		// An unnamed wrapper must not erase the ancestor's name, or a text run
		// three levels below its own label looks like new information.
		childName := name
		if childName == "" {
			childName = parentName
		}
		shown, hidden := 0, 0
		for _, c := range n.ChildIds {
			childOutline := outline && shown < maxSiblings
			childHasContent := walk(c, nextDepth, ctxName, childName, childOutline)
			if childHasContent {
				hasContent = true
				if childOutline {
					shown++
				} else if outline {
					hidden++
				}
			}
		}
		if hidden > 0 {
			fmt.Fprintf(&sb, "%s… %d more here (use `find` to locate one)\n", strings.Repeat(" ", nextDepth), hidden)
		}
		return printed || hasContent
	}
	walk(root, 0, "", "", true)

	var out strings.Builder
	if wall := botWall(title, sb.String()); wall != "" {
		fmt.Fprintf(&out, "!! The site displayed %s, not the requested page. Stop here; do not retry, bypass the check, or continue the task.\n",
			wall)
	}
	fmt.Fprintf(&out, "Page: %q — %s\n", title, pageURL)

	// Delta-first. The first look at a page describes it whole. Every look after
	// that reports only what changed, because after an action that is the only
	// part the caller does not already know.
	//
	// Re-sending the whole page on every step is what makes an agent's context
	// grow with the square of its steps. It is the one cost the entire field pays
	// and nobody has removed — the fastest tools simply take a smaller photograph
	// of the same growing thing.
	prev := m.lastLook
	if prev == nil {
		if sb.Len() > outlineBudget {
			// Downsample rather than truncate. A huge page is mostly repetition —
			// navigation, footers, long lists — and what a caller needs is the
			// spine: what can be acted on, what the headings say, and the landmarks
			// that give the rest its place. Saying so is the point; silently
			// returning part of a page is how an agent ends up reasoning from
			// nothing.
			kept := 0
			for _, l := range lines {
				if l.important {
					out.WriteString(l.text)
					kept++
				}
			}
			fmt.Fprintf(&out,
				"\n!! This page is large, so it is described by its spine: %d of %d lines.\n"+
					"   Shown: everything that can be acted on, the headings, the landmarks.\n"+
					"   Left out: repeated structure — navigation, footers, long lists.\n"+
					"   The text of the page is in browser_read; ask for a named element to reach the rest.\n",
				kept, len(lines))
		} else {
			out.WriteString(sb.String())
		}
	} else {
		writeDelta(&out, targets, prev)
	}

	if len(targets) > 0 {
		m.remember(targets)
		out.WriteString("\nAct on any of these by name — no ref needed:\n")
		shown := 0
		for _, t := range targets {
			if prev != nil && sameAsPrev(prev, t) {
				continue // named on the previous look; the delta line already lists it
			}
			line := "  " + describe(t.Role, t.Name, t.Value)
			if c := t.Attrs["context"]; c != "" {
				line += "   (in " + c + ")"
			}
			fmt.Fprintf(&out, "%s\n", line)
			shown++
		}
		if prev != nil && shown == 0 {
			out.WriteString("  (nothing new — every target was listed on the previous look)\n")
		}
	}

	// Console errors, folded in with the page. Playwright MCP reports them this way
	// and it is the one thing in this lane their output had that ours did not. An
	// agent reading a page that is throwing is reading a page that will misbehave,
	// and it should not have to know to ask separately.
	if o, ok := interface{}(lt).(contracts.Observer); ok {
		out.WriteString(consoleErrors(o.Console()))
	}

	// Remember this description so the next look can be a delta against it.
	m.lastLook = make(map[string]contracts.Element, len(targets))
	for _, t := range targets {
		m.lastLook[t.Handle] = t
	}

	return contracts.PageView{
		URL:     pageURL,
		Title:   title,
		Outline: strings.TrimRight(out.String(), "\n"),
		Targets: targets,
		Nodes:   nodes,
		Tokens:  out.Len() / 4,
	}, nil
}

// outlineLine is one line of the outline, and whether it belongs to the page's
// spine: the things that can be acted on, the headings, and the landmarks that
// give the rest its context.
type outlineLine struct {
	text      string
	important bool
}

// spineRoles are the roles kept when a page is too large to send whole.
var spineRoles = map[string]bool{
	"heading": true, "navigation": true, "main": true, "banner": true,
	"contentinfo": true, "complementary": true, "region": true, "form": true,
	"search": true, "dialog": true, "list": false, "generic": false,
}

// outlineBudget is the point past which a page is described by its spine instead of
// in full. Around 10k tokens: large enough that almost every page is sent whole,
// small enough that a page with thousands of rows does not arrive as thousands of
// rows.
const outlineBudget = 12000

// consoleErrors renders recent console errors as one line, or "" when there are
// none. Only errors: a page that throws is the one an agent needs to know about,
// and warnings on a normal page are noise.
func consoleErrors(msgs []contracts.ConsoleMessage) string {
	var errs []string
	for _, m := range msgs {
		if strings.EqualFold(m.Level, "error") {
			if t := squeeze(m.Text); t != "" {
				errs = append(errs, t)
			}
		}
	}
	if len(errs) == 0 {
		return ""
	}
	// A page usually repeats one failure; the last few are the story.
	if len(errs) > 4 {
		errs = errs[len(errs)-4:]
	}
	for i, e := range errs {
		if len(e) > 120 {
			errs[i] = e[:120] + "\u2026"
		}
	}
	return "!! The page is reporting errors — it may misbehave:\n    " +
		strings.Join(errs, "\n    ") + "\n"
}

// sameAsPrev reports whether an element reads exactly as it did last time.
func sameAsPrev(prev map[string]contracts.Element, t contracts.Element) bool {
	p, ok := prev[t.Handle]
	if !ok {
		return false
	}
	return describe(p.Role, p.Name, p.Value) == describe(t.Role, t.Name, t.Value)
}

// writeDelta reports what changed since the previous look, actionable first. What
// did not change is still named — in one line rather than not at all — so a caller
// keeps the ability to act on it by name without paying to be told about it twice.
func writeDelta(out *strings.Builder, now []contracts.Element, prev map[string]contracts.Element) {
	cur := make(map[string]contracts.Element, len(now))
	for _, t := range now {
		cur[t.Handle] = t
	}

	var added, changed, gone, still []contracts.Element
	for _, t := range now {
		p, ok := prev[t.Handle]
		switch {
		case !ok:
			added = append(added, t)
		case describe(p.Role, p.Name, p.Value) != describe(t.Role, t.Name, t.Value):
			changed = append(changed, t)
		default:
			still = append(still, t)
		}
	}
	for h, p := range prev {
		if _, ok := cur[h]; !ok {
			gone = append(gone, p)
		}
	}

	byHandle := func(s []contracts.Element) {
		sort.SliceStable(s, func(i, j int) bool { return s[i].Handle < s[j].Handle })
	}
	byHandle(added)
	byHandle(changed)
	byHandle(gone)
	byHandle(still)

	if len(added)+len(changed)+len(gone) == 0 {
		fmt.Fprintf(out, "no change since the last look")
	} else {
		fmt.Fprintf(out, "delta since the last look: %d added, %d changed, %d gone",
			len(added), len(changed), len(gone))
	}
	if len(still) > 0 {
		fmt.Fprintf(out, " (%d unchanged)", len(still))
	}
	out.WriteString("\n")

	for _, t := range added {
		fmt.Fprintf(out, "  +[%s] %s\n", t.Handle, describe(t.Role, t.Name, t.Value))
	}
	for _, t := range changed {
		fmt.Fprintf(out, "  ~[%s] %s\n", t.Handle, describe(t.Role, t.Name, t.Value))
	}
	for _, t := range gone {
		fmt.Fprintf(out, "  -[%s] %s\n", t.Handle, describe(t.Role, t.Name, t.Value))
	}

	if len(still) > 0 {
		seen := map[string]bool{}
		names := make([]string, 0, len(still))
		for _, t := range still {
			n := squeeze(t.Name)
			if n == "" || seen[n] {
				continue
			}
			seen[n] = true
			names = append(names, strconv.Quote(n))
		}
		const maxNames = 12
		if len(names) > maxNames {
			extra := len(names) - maxNames
			names = append(names[:maxNames], fmt.Sprintf("… %d more", extra))
		}
		if len(names) > 0 {
			fmt.Fprintf(out, "unchanged and still actionable: %s\n", strings.Join(names, ", "))
		}
	}
}

// botWall reports whether this is a bot-protection interstitial rather than the
// page the caller asked for.
//
// Returning the challenge page as though it were the site is worse than failing:
// an agent reads "Just a moment..." and believes it has the content, then reasons
// from nothing. Naming it turns a silently wrong answer into a clear one, and it
// is the honest thing to do — defeating the check is a different matter and is
// deliberately not attempted.
//
// Titles are checked first because they are unambiguous; the body checks are
// narrow enough not to fire on an ordinary page.
func botWall(title, body string) string {
	t := strings.ToLower(strings.TrimSpace(title))
	switch {
	case strings.Contains(t, "just a moment"):
		return "Cloudflare's browser check"
	case strings.Contains(t, "attention required"):
		return "Cloudflare's block page"
	case strings.Contains(t, "sorry"):
		return "Google's bot check"
	case strings.Contains(t, "are you a robot"), strings.Contains(t, "verify you are human"):
		return "a human check"
	case strings.Contains(t, "access denied"), strings.Contains(t, "forbidden"), strings.Contains(t, "403"):
		return "an access denial"
	}
	b := strings.ToLower(body)
	switch {
	case strings.Contains(b, "checking your browser before accessing"):
		return "Cloudflare's browser check"
	case strings.Contains(b, "enable javascript and cookies to continue"):
		return "a JavaScript and cookie check"
	case strings.Contains(b, "unusual traffic from your computer network"):
		return "Google's bot check"
	case strings.Contains(b, "access denied"), strings.Contains(b, "access denial"),
		strings.Contains(b, "403 forbidden"), strings.Contains(b, "forbidden"),
		strings.Contains(b, "request blocked"), strings.Contains(b, "you do not have permission"),
		strings.Contains(b, "not authorized to access"):
		return "an access denial"
	}
	return ""
}

// describe renders one element the way a person would say it.
func describe(role, name, value string) string {
	if role == "StaticText" {
		role = "text"
	}
	switch {
	case name != "" && value != "" && value != name:
		return fmt.Sprintf("%s %q = %q", role, name, value)
	case name != "":
		return fmt.Sprintf("%s %q", role, name)
	case value != "":
		return fmt.Sprintf("%s = %q", role, value)
	default:
		return role
	}
}

// stateOf renders the states a person can see at a glance.
func stateOf(n axFullNode) string {
	var parts []string
	for _, p := range n.Properties {
		v := asString(p.Value.Value)
		switch p.Name {
		case "required":
			if v == "true" {
				parts = append(parts, "required")
			}
		case "disabled":
			if v == "true" {
				parts = append(parts, "disabled")
			}
		case "checked":
			if v == "true" {
				parts = append(parts, "checked")
			} else if v == "false" {
				parts = append(parts, "unchecked")
			}
		case "expanded":
			if v == "true" {
				parts = append(parts, "expanded")
			} else if v == "false" {
				parts = append(parts, "collapsed")
			}
		case "invalid":
			if v != "" && v != "false" {
				parts = append(parts, "invalid")
			}
		}
	}
	if asString(n.Value.Value) == "" && isField(n) {
		parts = append(parts, "empty")
	}
	return strings.Join(parts, ", ")
}

func isField(n axFullNode) bool {
	switch asString(n.Role.Value) {
	case "textbox", "searchbox", "combobox", "spinbutton":
		return true
	}
	return false
}

// affordance says what an element will do, in the words a person would use. It
// is the difference between "button 'Sign in'" and knowing that pressing it
// submits the form.
// propValue returns one accessibility property as text, or "".
func propValue(n axFullNode, name string) string {
	for _, p := range n.Properties {
		if p.Name == name {
			return asString(p.Value.Value)
		}
	}
	return ""
}

// shortURL trims a URL to what identifies it: no scheme, no trailing slash, and a
// cap. The outline is read by an agent that pays per character, so a destination
// that runs to two hundred characters is worth less than one that runs to sixty.
func shortURL(u string) string {
	u = strings.TrimPrefix(strings.TrimPrefix(u, "https://"), "http://")
	u = strings.TrimSuffix(u, "/")
	if len(u) > 64 {
		u = u[:64] + "\u2026"
	}
	return u
}

func affordance(role string, n axFullNode) string {
	for _, p := range n.Properties {
		if p.Name == "hasPopup" && asString(p.Value.Value) != "" && asString(p.Value.Value) != "false" {
			return "opens a menu"
		}
	}
	switch role {
	case "textbox", "searchbox", "spinbutton":
		return "type here"
	case "combobox", "listbox":
		return "choose a value"
	case "checkbox", "radio", "switch":
		return "toggle"
	case "button":
		return "click"
	case "link":
		// Say where it goes. "follows a link" on its own leaves the caller to click
		// and find out, which costs a step and a whole page read. Every rival in
		// this lane prints the destination — it is the one thing their output had
		// that ours did not, and reading the previews side by side is what showed
		// it. The URL is already in the accessibility node, so this costs no round
		// trip; it costs characters, which is why it is trimmed.
		if u := propValue(n, "url"); u != "" {
			return shortURL(u)
		}
		return ""
	case "slider":
		return "drag to set a value"
	case "tab":
		return "switch to this tab"
	case "menuitem":
		return "choose this menu item"
	case "option":
		return "select this option"
	}
	return ""
}

// Resolve finds the elements a person's description refers to. It reports every
// match and never chooses between them: a caller that is about to act must
// refuse an ambiguous target rather than guess, which is what prevents a
// misclick.
func (m *ZeroDOMMapper) Resolve(ctx context.Context, tab contracts.Tab, query string) ([]contracts.Element, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, fmt.Errorf("target is empty")
	}

	// 1. Prefer an exact name from the most recent live accessibility look. Some
	// trees expose the same name on a control and its gridcell/generic wrappers;
	// prefer a known interactive role when present, but preserve duplicate
	// actionable matches so the caller can refuse ambiguity. The DOM text scan
	// below can also expose only a repeated piece of a control's name (for example,
	// the day number "14"), making an otherwise exact target look ambiguous.
	// lastLook is replaced with the complete current target set by Look.
	var observedExact []contracts.Element
	for _, e := range m.lastLook {
		if e.Name != "" && strings.EqualFold(strings.TrimSpace(e.Name), q) {
			observedExact = append(observedExact, e)
		}
	}
	if len(observedExact) > 0 {
		var actionableExact []contracts.Element
		for _, e := range observedExact {
			if interactiveRoles[strings.ToLower(strings.TrimSpace(e.Role))] {
				actionableExact = append(actionableExact, e)
			}
		}
		if len(actionableExact) > 0 {
			observedExact = actionableExact
		} else {
			// Chrome may expose a visually clickable, non-semantic target only as a
			// generic AX node. That handle cannot be resolved by role/name at click time.
			// Prefer an exact current deep DOM locator for such a target when available;
			// if it is not found, retain the observed AX target rather than guessing.
			genericExact := false
			for _, e := range observedExact {
				role := strings.ToLower(strings.TrimSpace(e.Role))
				if role == "generic" || role == "statictext" {
					genericExact = true
					break
				}
			}
			if genericExact {
				found, findErr := m.Find(ctx, tab, q, "text")
				if findErr == nil {
					var deepExact []contracts.Element
					for _, e := range found {
						if !strings.EqualFold(strings.TrimSpace(e.Name), q) {
							continue
						}
						locator, ok := m.Locator(e.Handle)
						if ok && strings.HasPrefix(locator, contracts.DeepPrefix) {
							deepExact = append(deepExact, e)
						}
					}
					if len(deepExact) > 0 {
						sort.SliceStable(deepExact, func(i, j int) bool { return deepExact[i].Handle < deepExact[j].Handle })
						return deepExact, nil
					}
				}
			}
		}
		sort.SliceStable(observedExact, func(i, j int) bool { return observedExact[i].Handle < observedExact[j].Handle })
		return observedExact, nil
	}

	// 2. An exact name from the deep scan is better than a substring, so prefer it.
	els, err := m.Find(ctx, tab, q, "text")
	if err != nil {
		return nil, err
	}
	var exact []contracts.Element
	for _, e := range els {
		if strings.EqualFold(strings.TrimSpace(e.Name), q) {
			exact = append(exact, e)
		}
	}
	if len(exact) > 0 {
		return exact, nil
	}
	if len(els) > 0 {
		return els, nil
	}

	// 3. Nothing matched. A caller — often a model — may describe the target
	// ("the Email field") rather than quote it, so retry on significant words.
	// For multiword names, require multiple independent terms to match: otherwise
	// a missing long target such as an airport name can resolve to an unrelated
	// control that happens to contain one common word such as "International".
	words := significantWords(q)
	minOverlap := requiredSignificantWordOverlap(words)
	for _, w := range words {
		got, gerr := m.Find(ctx, tab, w, "text")
		if gerr != nil || len(got) == 0 {
			continue
		}
		if minOverlap <= 1 {
			return got, nil
		}
		var supported []contracts.Element
		for _, candidate := range got {
			if significantWordOverlap(candidate.Name, words) >= minOverlap {
				supported = append(supported, candidate)
			}
		}
		if len(supported) > 0 {
			return supported, nil
		}
	}

	// 4. Last resort: the list `look` handed the caller. It says "act on any of
	// these by name", so a name from that list must resolve — otherwise we
	// advertise targets and then refuse to act on them. This runs last so it
	// cannot make an ordinary target ambiguous; it only reaches what nothing else
	// can, such as a control the browser reports as clickable whose role we do
	// not model.
	var advertised []contracts.Element
	for _, e := range m.refMeta {
		if e.Name != "" && strings.EqualFold(strings.TrimSpace(e.Name), q) {
			advertised = append(advertised, e)
		}
	}
	if len(advertised) > 0 {
		sort.SliceStable(advertised, func(i, j int) bool { return advertised[i].Handle < advertised[j].Handle })
		return advertised, nil
	}
	return nil, nil
}

// significantWords returns the words of a phrase that are worth matching on,
// longest first: "the Email field" should try "Email", not "the".
func significantWords(q string) []string {
	stop := map[string]bool{
		"the": true, "a": true, "an": true, "this": true, "that": true, "its": true,
		"field": true, "button": true, "link": true, "box": true, "input": true,
		"click": true, "type": true, "into": true, "on": true, "in": true, "to": true,
		"and": true, "for": true, "with": true, "please": true,
	}
	var out []string
	for _, w := range strings.FieldsFunc(q, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if len(w) < 2 || stop[strings.ToLower(w)] {
			continue
		}
		out = append(out, w)
	}
	sort.SliceStable(out, func(i, j int) bool { return len(out[i]) > len(out[j]) })
	return out
}

func requiredSignificantWordOverlap(words []string) int {
	switch n := len(words); {
	case n <= 1:
		return n
	case n < 5:
		return 2
	default:
		return (n + 1) / 2
	}
}

func significantWordOverlap(name string, words []string) int {
	lowerName := strings.ToLower(name)
	seen := make(map[string]bool, len(words))
	matched := 0
	for _, word := range words {
		lowerWord := strings.ToLower(word)
		if seen[lowerWord] {
			continue
		}
		seen[lowerWord] = true
		if strings.Contains(lowerName, lowerWord) {
			matched++
		}
	}
	return matched
}

// squeeze collapses the whitespace a landmark's name carries from the markup. An
// accessible name can hold newlines and runs of spaces, and a landmark is printed
// inside an error message — where a line break turns one candidate into two lines
// and makes the list hard to read, or to parse.
func squeeze(s string) string { return strings.Join(strings.Fields(s), " ") }

// linkHeadingLabel returns a concise, visible heading only when an oversized
// link's AX name contains that descendant heading. This avoids losing the actual
// destination while making a card target addressable by the title a person sees.
func linkHeadingLabel(n axFullNode, byID map[string]axFullNode) string {
	if asString(n.Role.Value) != "link" {
		return ""
	}
	fullName := squeeze(asString(n.Name.Value))
	if fullName == "" {
		return ""
	}
	var findHeading func([]string, int) string
	findHeading = func(ids []string, depth int) string {
		if depth > 6 {
			return ""
		}
		for _, id := range ids {
			child, ok := byID[id]
			if !ok {
				continue
			}
			if asString(child.Role.Value) == "heading" {
				if name := squeeze(asString(child.Name.Value)); name != "" {
					return name
				}
			}
			if name := findHeading(child.ChildIds, depth+1); name != "" {
				return name
			}
		}
		return ""
	}
	heading := findHeading(n.ChildIds, 0)
	if heading == "" || len(fullName) <= len(heading)+32 || !strings.Contains(strings.ToLower(fullName), strings.ToLower(heading)) {
		return ""
	}
	return heading
}
