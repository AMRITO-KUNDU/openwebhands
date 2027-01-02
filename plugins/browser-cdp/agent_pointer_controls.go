package browser

import (
	"strings"
	"unicode/utf8"

	"github.com/go-rod/rod/lib/proto"
)

// Pointer evidence supplements (never changes) browser-computed AX roles.
// It exposes only a DOM-confirmed clickable generic control with visible
// short text, or the visible explicit label of an otherwise transparent
// native radio/checkbox. It does not infer actions from words or CSS classes.
type pointerEvidence struct {
	Kind     string
	Name     string
	Target   proto.DOMBackendNodeID
	Disabled bool
	Checked  bool
}

var pointerStyles = []string{"opacity", "visibility", "pointer-events", "cursor"}

func snapshotString(table []string, i proto.DOMSnapshotStringIndex) string {
	if int(i) < 0 || int(i) >= len(table) {
		return ""
	}
	return table[i]
}
func snapshotHasAttr(n semanticDOM, table []string, key string) bool {
	if n.document == nil || n.document.Nodes == nil || n.index >= len(n.document.Nodes.Attributes) {
		return false
	}
	a := n.document.Nodes.Attributes[n.index]
	for i := 0; i+1 < len(a); i += 2 {
		if snapshotString(table, a[i]) == key {
			return true
		}
	}
	return false
}
func pointerAXBool(n *proto.AccessibilityAXNode, key string) bool {
	for _, p := range n.Properties {
		if string(p.Name) == key && axString(p.Value) == "true" {
			return true
		}
	}
	return false
}

func pointerControls(dom *proto.DOMSnapshotCaptureSnapshotResult, ax []*proto.AccessibilityAXNode, hidden map[proto.DOMBackendNodeID]bool) map[proto.DOMBackendNodeID]pointerEvidence {
	out := map[proto.DOMBackendNodeID]pointerEvidence{}
	if dom == nil {
		return out
	}
	byBackend := map[proto.DOMBackendNodeID]*proto.AccessibilityAXNode{}
	texts := map[proto.DOMBackendNodeID]string{}
	for _, n := range ax {
		if n.Ignored || n.BackendDOMNodeID == 0 {
			continue
		}
		role := axString(n.Role)
		if role == "StaticText" {
			if !hidden[n.BackendDOMNodeID] {
				texts[n.BackendDOMNodeID] = axString(n.Name)
			}
		} else if role != "InlineTextBox" {
			byBackend[n.BackendDOMNodeID] = n
		}
	}
	table := dom.Strings
	for _, d := range dom.Documents {
		if d.Nodes == nil || d.Layout == nil {
			continue
		}
		n := d.Nodes
		count := len(n.BackendNodeID)
		if len(n.ParentIndex) < count || len(n.NodeName) < count {
			continue
		}
		// Use native computed styles and recorded clickability, not CSS class names.
		layout := make([]int, count)
		for i := range layout {
			layout[i] = -1
		}
		for j, i := range d.Layout.NodeIndex {
			if i >= 0 && i < count {
				layout[i] = j
			}
		}
		style := func(i, k int) string {
			j := layout[i]
			if j < 0 || j >= len(d.Layout.Styles) || k >= len(d.Layout.Styles[j]) {
				return ""
			}
			return snapshotString(table, d.Layout.Styles[j][k])
		}
		box := func(i int) bool {
			j := layout[i]
			if j < 0 || j >= len(d.Layout.Bounds) {
				return false
			}
			b := d.Layout.Bounds[j]
			return len(b) >= 4 && b[2] >= 8 && b[3] >= 8
		}
		clickable := make([]bool, count)
		if n.IsClickable != nil {
			for _, i := range n.IsClickable.Index {
				if i >= 0 && i < count {
					clickable[i] = true
				}
			}
		}
		attr := func(i int, k string) string { return semanticAttr(semanticDOM{document: d, index: i}, table, k) }
		tag := func(i int) string { return snapshotString(table, n.NodeName[i]) }
		blocked := make([]bool, count)
		nativeAncestor := make([]bool, count)
		nativeCount := make([]int, count)
		text := make([]string, count)
		parts := make([]int, count)
		ids := map[string]int{}
		dupIDs := map[string]bool{}
		labels := map[string][]int{}
		for i, b := range n.BackendNodeID {
			p := n.ParentIndex[i]
			blocked[i] = attr(i, "aria-hidden") == "true" || attr(i, "aria-disabled") == "true" || snapshotHasAttr(semanticDOM{document: d, index: i}, table, "inert")
			if p >= 0 && p < i {
				blocked[i] = blocked[i] || blocked[p]
				nativeAncestor[i] = nativeAncestor[p] || nativeCount[p] > 0
			}
			a := byBackend[b]
			if a != nil && actionableRole(axString(a.Role)) {
				nativeCount[i] = 1
			}
			if v := texts[b]; v != "" {
				text[i] = v
				parts[i] = 1
			}
			if id := attr(i, "id"); id != "" {
				if _, ok := ids[id]; ok {
					dupIDs[id] = true
				}
				ids[id] = i
			}
			if tag(i) == "LABEL" && attr(i, "for") != "" {
				labels[attr(i, "for")] = append(labels[attr(i, "for")], i)
			}
		}
		// Build compact text labels only from rendered accessibility text. A large
		// clickable container, nested native input, or ambiguous text is not a
		// candidate. Reverse accumulation preserves DOM order.
		for i := count - 1; i >= 0; i-- {
			p := n.ParentIndex[i]
			if p < 0 || p >= i {
				continue
			}
			nativeCount[p] += nativeCount[i]
			if parts[i] > 0 {
				parts[p] += parts[i]
				if parts[p] <= 3 {
					text[p] = strings.TrimSpace(text[i] + " " + text[p])
					if utf8.RuneCountInString(text[p]) > 100 {
						parts[p] = 4
						text[p] = ""
					}
				}
			}
		}
		candidate := make([]bool, count)
		for i, b := range n.BackendNodeID {
			a := byBackend[b]
			if a == nil || axString(a.Role) != "generic" || !clickable[i] || hidden[b] || blocked[i] || nativeAncestor[i] || nativeCount[i] > 0 || !box(i) || style(i, 2) == "none" || style(i, 3) != "pointer" {
				continue
			}
			if tag(i) != "DIV" && tag(i) != "SPAN" {
				continue
			}
			if parts[i] < 1 || parts[i] > 3 || text[i] == "" || utf8.RuneCountInString(text[i]) > 100 {
				continue
			}
			candidate[i] = true
		}
		// Do not duplicate nested clickable wrappers. The deepest corroborated
		// target wins only when its parent has no independent pointer surface.
		nested := make([]bool, count)
		for i := count - 1; i >= 0; i-- {
			p := n.ParentIndex[i]
			if p >= 0 && p < i && (candidate[i] || nested[i]) {
				nested[p] = true
			}
		}
		for i, b := range n.BackendNodeID {
			if candidate[i] && !nested[i] {
				out[b] = pointerEvidence{Kind: "pointer", Name: strings.Join(strings.Fields(text[i]), " "), Target: b}
			}
			// A transparent native checkbox/radio with an actual explicit visible
			// label is not a phantom hidden control: the label is its pointer target.
			a := byBackend[b]
			if a == nil || tag(i) != "INPUT" || !hidden[b] || style(i, 0) != "0" || blocked[i] || !box(i) {
				continue
			}
			role := axString(a.Role)
			if role != "radio" && role != "checkbox" {
				continue
			}
			if attr(i, "type") != role || axString(a.Name) == "" {
				continue
			}
			id := attr(i, "id")
			if id == "" || dupIDs[id] || ids[id] != i {
				continue
			}
			var shown []int
			for _, li := range labels[id] {
				if !hidden[n.BackendNodeID[li]] && !blocked[li] && box(li) && nativeCount[li] == 0 {
					shown = append(shown, li)
				}
			}
			if len(shown) != 1 {
				continue
			}
			li := shown[0]
			disabled := pointerAXBool(a, "disabled") || snapshotHasAttr(semanticDOM{document: d, index: i}, table, "disabled")
			if !disabled && (!clickable[li] || style(li, 2) == "none") {
				continue
			}
			out[b] = pointerEvidence{Kind: "label", Name: axString(a.Name), Target: n.BackendNodeID[li], Disabled: disabled, Checked: pointerAXBool(a, "checked")}
		}
	}
	return out
}
