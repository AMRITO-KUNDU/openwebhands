package browser

import (
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/go-rod/rod/lib/proto"
)

// Hints are evidence about the control, not substitutes for its accessible
// name. Never use a hint for binding or for interpreting an action.
type semanticDOM struct {
	document *proto.DOMSnapshotDocumentSnapshot
	index    int
}

func semanticDOMIndex(dom *proto.DOMSnapshotCaptureSnapshotResult) map[proto.DOMBackendNodeID]semanticDOM {
	out := make(map[proto.DOMBackendNodeID]semanticDOM)
	if dom == nil {
		return out
	}
	for _, doc := range dom.Documents {
		if doc.Nodes == nil {
			continue
		}
		for i, backend := range doc.Nodes.BackendNodeID {
			if backend != 0 {
				out[backend] = semanticDOM{document: doc, index: i}
			}
		}
	}
	return out
}

func semanticAttr(node semanticDOM, stringsTable []string, key string) string {
	if node.document == nil || node.document.Nodes == nil || node.index >= len(node.document.Nodes.Attributes) {
		return ""
	}
	attrs := node.document.Nodes.Attributes[node.index]
	for i := 0; i+1 < len(attrs); i += 2 {
		k, v := int(attrs[i]), int(attrs[i+1])
		if k >= 0 && k < len(stringsTable) && v >= 0 && v < len(stringsTable) && stringsTable[k] == key {
			return stringsTable[v]
		}
	}
	return ""
}

func boundedHint(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	// Keep valid UTF-8 and limit each hint, without truncating the actual name.
	if utf8.RuneCountInString(s) > 96 {
		r := []rune(s)
		s = string(r[:93]) + "..."
	}
	return s
}

// A short route (not a full URL) can distinguish anonymous links such as an
// up-vote link. Never emit credentials, query strings, fragments or script URLs.
func routeHint(href string) string {
	u, err := url.Parse(strings.TrimSpace(href))
	if err != nil || (u.Scheme != "" && u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return ""
	}
	if u.EscapedPath() == "/" {
		return "route: /"
	}
	p := strings.Trim(u.EscapedPath(), "/")
	// Use only the first path segment: URLs may contain private IDs or secrets.
	if i := strings.IndexByte(p, '/'); i >= 0 {
		p = p[:i]
	}
	if p == "" || p == "." || p == ".." || len(p) > 32 {
		return ""
	}
	// Don't guess at encoded, numeric or token-looking path segments.
	for _, ch := range p {
		if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '-' || ch == '_') {
			return ""
		}
	}
	return "route: " + p
}

func itemRole(role string) bool {
	switch role {
	case "article", "row", "LayoutTableRow", "listitem", "cell", "LayoutTableCell", "group", "dialog", "form", "region":
		return true
	}
	return false
}

func contextLabel(name string) bool {
	// A short ordinal like 1. is not the content of a story or card.
	return name != "" && !(len(name) <= 6 && strings.Trim(name, "0123456789. ") == "")
}

func contextualHint(n *proto.AccessibilityAXNode, byID map[proto.AccessibilityAXNodeID]*proto.AccessibilityAXNode, hidden map[proto.DOMBackendNodeID]bool) string {
	// Context must come from a visible semantic item, not from the page title
	// or a whole navigation menu. Prefer nearby labels over arbitrary text.
	for parent := byID[n.ParentID]; parent != nil; parent = byID[parent.ParentID] {
		if !itemRole(axString(parent.Role)) || parent.Ignored || hidden[parent.BackendDOMNodeID] {
			continue
		}
		if name := axString(parent.Name); contextLabel(name) && name != axString(n.Name) {
			return boundedHint(name)
		}
		seen := map[proto.AccessibilityAXNodeID]bool{}
		var scan func(*proto.AccessibilityAXNode, int) string
		scan = func(child *proto.AccessibilityAXNode, depth int) string {
			if child == nil || child.NodeID == n.NodeID || seen[child.NodeID] || depth > 4 || hidden[child.BackendDOMNodeID] || len(seen) > 40 {
				return ""
			}
			seen[child.NodeID] = true
			role, name := axString(child.Role), axString(child.Name)
			if !child.Ignored && contextLabel(name) && name != axString(n.Name) && (role == "heading" || role == "cell" || role == "LayoutTableCell" || role == "rowheader" || role == "link") {
				return boundedHint(name)
			}
			for _, id := range child.ChildIDs {
				if name := scan(byID[id], depth+1); name != "" {
					return name
				}
			}
			return ""
		}
		for _, id := range parent.ChildIDs {
			if name := scan(byID[id], 0); name != "" {
				return name
			}
		}
	}
	return ""
}

func controlHint(n *proto.AccessibilityAXNode, duplicate bool, byID map[proto.AccessibilityAXNodeID]*proto.AccessibilityAXNode, hidden map[proto.DOMBackendNodeID]bool, dom semanticDOM, table []string) string {
	name := axString(n.Name)
	description := axString(n.Description)
	// Real accessibility descriptions are useful, but avoid repeating the name.
	if description != "" && description != name && !strings.Contains(name, description) {
		return boundedHint(description)
	}
	if name != "" && !duplicate {
		return ""
	}
	var clues []string
	if name == "" {
		for _, key := range []string{"title", "alt", "placeholder", "name"} {
			if v := boundedHint(semanticAttr(dom, table, key)); v != "" {
				clues = append(clues, key+": "+v)
				break
			}
		}
		if len(clues) == 0 && axString(n.Role) == "link" {
			if route := routeHint(semanticAttr(dom, table, "href")); route != "" {
				clues = append(clues, route)
			}
		}
	}
	if label := contextualHint(n, byID, hidden); label != "" {
		clues = append(clues, "in: "+label)
	}
	return boundedHint(strings.Join(clues, "; "))
}

// Only aggregate roles legitimately subsume static descendant text. A page
// or landmark name is a label, not the contents of that region.
func aggregatesText(role string) bool {
	if actionableRole(role) {
		return true
	}
	switch role {
	case "heading", "cell", "rowheader", "columnheader":
		return true
	}
	return false
}

// Native label text is redundant only if Chrome actually used that label as
// the complete name of a retained visible control. Do not discard headings,
// descriptions or text merely because the same string occurs elsewhere.
func nativeLabelSources(n *proto.AccessibilityAXNode, labels map[proto.DOMBackendNodeID]map[string]bool) {
	if n.Name == nil || axString(n.Name) == "" {
		return
	}
	name := axString(n.Name)
	for _, source := range n.Name.Sources {
		if source == nil || source.Superseded || source.Invalid {
			continue
		}
		switch source.NativeSource {
		case proto.AccessibilityAXValueNativeSourceTypeLabel, proto.AccessibilityAXValueNativeSourceTypeLabelfor, proto.AccessibilityAXValueNativeSourceTypeLabelwrapped:
		default:
			continue
		}
		for _, value := range []*proto.AccessibilityAXValue{source.NativeSourceValue, source.Value} {
			if value == nil {
				continue
			}
			for _, rel := range value.RelatedNodes {
				if rel == nil || rel.BackendDOMNodeID == 0 {
					continue
				}
				if labels[rel.BackendDOMNodeID] == nil {
					labels[rel.BackendDOMNodeID] = map[string]bool{}
				}
				labels[rel.BackendDOMNodeID][name] = true
			}
		}
	}
}

func redundantNativeLabel(node semanticDOM, name string, labels map[proto.DOMBackendNodeID]map[string]bool) bool {
	if node.document == nil || node.document.Nodes == nil || len(labels) == 0 {
		return false
	}
	d := node.document.Nodes
	for i := node.index; i >= 0 && i < len(d.BackendNodeID); {
		if labels[d.BackendNodeID[i]][name] {
			return true
		}
		if i >= len(d.ParentIndex) || d.ParentIndex[i] >= i {
			break
		}
		i = d.ParentIndex[i]
	}
	return false
}
