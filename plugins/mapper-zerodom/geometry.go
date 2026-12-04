package mapper

import (
	"context"
	"encoding/json"
	"math"
	"strconv"
	"strings"
)

// Is it there, is it usable, and should it be described at all?
//
// An element that exists but is covered by a cookie banner is not clickable, and
// an agent that is told "button Buy" when the banner is on top will click the
// banner. The same pass marks password and one-time-code fields so they never
// enter the page view.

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
