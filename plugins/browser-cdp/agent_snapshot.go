package browser

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// Browser identities, not DOM positions, back agent references. The loader
// changes even on same-URL reloads. Never recover by matching duplicate names.
type agentRef struct {
	Document      string
	Backend       proto.DOMBackendNodeID
	Role          string
	Name          string
	Frames        []proto.DOMBackendNodeID
	Context       string
	LayoutContext string                 `json:",omitempty"`
	PointerKind   string                 `json:",omitempty"`
	PointerName   string                 `json:",omitempty"`
	PointerTarget proto.DOMBackendNodeID `json:",omitempty"`
}

var agentEpoch atomic.Uint64
var agentRefSequence atomic.Uint64

func documentIdentity(page *rod.Page) (string, error) {
	f, err := (proto.PageGetFrameTree{}).Call(page)
	if err != nil {
		return "", err
	}
	if f == nil || f.FrameTree == nil || f.FrameTree.Frame == nil {
		return "", fmt.Errorf("no document identity")
	}
	var find func(*proto.PageFrameTree) *proto.PageFrame
	find = func(tree *proto.PageFrameTree) *proto.PageFrame {
		if tree == nil || tree.Frame == nil {
			return nil
		}
		if tree.Frame.ID == page.FrameID {
			return tree.Frame
		}
		for _, child := range tree.ChildFrames {
			if found := find(child); found != nil {
				return found
			}
		}
		return nil
	}
	frame := find(f.FrameTree)
	if frame == nil {
		return "", fmt.Errorf("frame document unavailable")
	}
	return string(page.TargetID) + ":" + string(frame.ID) + ":" + string(frame.LoaderID), nil
}

func axString(value *proto.AccessibilityAXValue) string {
	if value == nil {
		return ""
	}
	return strings.Join(strings.Fields(value.Value.Str()), " ")
}

func actionableRole(role string) bool {
	switch role {
	case "button", "link", "textbox", "searchbox", "combobox", "checkbox", "radio", "switch", "slider", "spinbutton", "tab", "menuitem", "menuitemcheckbox", "menuitemradio", "option", "listbox", "treeitem", "disclosuretriangle", "DisclosureTriangle", "scrollbar":
		return true
	}
	return false
}

func compactRole(role string) string {
	switch role {
	case "RootWebArea":
		return "page"
	case "StaticText":
		return "text"
	case "Iframe", "IframePresentational":
		return "iframe"
	case "DisclosureTriangle":
		return "button"
	}
	return role
}

func keepRole(role, name string) bool {
	if actionableRole(role) {
		return true
	}
	switch role {
	case "RootWebArea", "heading", "navigation", "main", "banner", "contentinfo", "complementary", "region", "form", "dialog", "alertdialog", "alert", "status", "table", "row", "list", "listitem", "article", "group", "search", "toolbar", "menu", "menubar", "tablist", "tree", "radiogroup", "feed", "Iframe", "IframePresentational":
		return role != "group" || name != ""
	case "StaticText", "img", "cell", "columnheader", "rowheader":
		return name != ""
	}
	return false
}

// itemContext captures the nearest semantic item, excluding mutable control
// values and labels. It uses DOM identity of the item plus human-readable
// context; moving an unchanged article preserves the reference but recycling
// its button for a differently named article does not.
func itemContext(n *proto.AccessibilityAXNode, byID map[proto.AccessibilityAXNodeID]*proto.AccessibilityAXNode, cache map[proto.AccessibilityAXNodeID]string) string {
	for p := byID[n.ParentID]; p != nil; p = byID[p.ParentID] {
		role := axString(p.Role)
		if role != "article" && role != "row" && role != "listitem" && !(role == "group" && axString(p.Name) != "") {
			continue
		}
		if cached, ok := cache[p.NodeID]; ok {
			return cached
		}
		h := sha256.New()
		fmt.Fprintf(h, "%d:%s:%q", p.BackendDOMNodeID, role, axString(p.Name))
		seen := map[proto.AccessibilityAXNodeID]bool{}
		var text func(*proto.AccessibilityAXNode)
		text = func(child *proto.AccessibilityAXNode) {
			if child == nil || seen[child.NodeID] {
				return
			}
			seen[child.NodeID] = true
			r := axString(child.Role)
			if actionableRole(r) || r == "InlineTextBox" {
				return
			}
			if !child.Ignored && (r == "heading" || r == "StaticText" || r == "rowheader" || r == "columnheader" || r == "cell") {
				fmt.Fprintf(h, "|%s:%q", r, axString(child.Name))
			}
			for _, id := range child.ChildIDs {
				text(byID[id])
			}
		}
		for _, id := range p.ChildIDs {
			text(byID[id])
		}
		digest := fmt.Sprintf("%x", h.Sum(nil))
		cache[p.NodeID] = digest
		return digest
	}
	return ""
}

func refSelector(document string, n *proto.AccessibilityAXNode, frames []proto.DOMBackendNodeID, context, layoutContext string, pointer pointerEvidence) string {
	raw, _ := json.Marshal(agentRef{Document: document, Backend: n.BackendDOMNodeID, Role: axString(n.Role), Name: axString(n.Name), Frames: frames, Context: context, LayoutContext: layoutContext, PointerKind: pointer.Kind, PointerName: pointer.Name, PointerTarget: pointer.Target})
	return contracts.AgentRefPrefix + base64.RawURLEncoding.EncodeToString(raw)
}

// AgentSnapshot compiles Chrome's accessibility tree rather than guessing ARIA
// names from the DOM. Passive text has a separate budget; controls are never
// dropped just because a long article precedes them.
func (t *CDPTab) AgentSnapshot(ctx context.Context, full bool) (contracts.Snapshot, error) {
	return t.AgentSnapshotScoped(ctx, full, "")
}

// AgentSnapshotScoped keeps only a CSS subtree of the current top-level DOM,
// not lines matching a substring. Exactly one selector match is required.
func (t *CDPTab) AgentSnapshotScoped(ctx context.Context, full bool, selector string) (contracts.Snapshot, error) {
	if err := t.Ensure(ctx); err != nil {
		return contracts.Snapshot{}, err
	}
	page, e := t.agentPage(ctx)
	if e != nil {
		return contracts.Snapshot{}, e
	}
	doc, err := documentIdentity(page)
	if err != nil {
		return contracts.Snapshot{}, err
	}

	// One batched layout read supplies opacity/visibility for AX nodes, including
	// descendants of an opacity-zero ancestor. AX alone can expose those controls.
	dom, err := (proto.DOMSnapshotCaptureSnapshot{ComputedStyles: pointerStyles}).Call(page)
	if err != nil {
		return contracts.Snapshot{}, fmt.Errorf("read visibility: %w", err)
	}
	hidden := hiddenAXNodes(dom)
	domIndex := semanticDOMIndex(dom)
	var scope map[proto.DOMBackendNodeID]bool
	if strings.TrimSpace(selector) != "" {
		elements, err := page.Elements(selector)
		if err != nil {
			return contracts.Snapshot{}, fmt.Errorf("invalid CSS selector: %w", err)
		}
		if len(elements) != 1 {
			return contracts.Snapshot{}, fmt.Errorf("scope selector must match exactly one element; matched %d", len(elements))
		}
		node, err := elements[0].Describe(0, false)
		if err != nil {
			return contracts.Snapshot{}, err
		}
		scope = scopeBackendNodes(dom, node.BackendNodeID)
		if len(scope) == 0 {
			return contracts.Snapshot{}, fmt.Errorf("scope unavailable; call snapshot again")
		}
	}
	end, err := documentIdentity(page)
	if err != nil || end != doc {
		return contracts.Snapshot{}, fmt.Errorf("document changed during snapshot; call snapshot again")
	}

	t.agentMu.Lock()
	defer t.agentMu.Unlock()
	if t.agentDocument != doc {
		t.agentDocument = doc
		t.agentEpoch = agentEpoch.Add(1)
		t.agentIDs = nil
	}
	epoch := t.agentEpoch
	nextIDs := make(map[string]uint64)
	if scope != nil {
		for k, v := range t.agentIDs {
			nextIDs[k] = v
		}
	}

	snap := contracts.Snapshot{}
	textBudget := 12000
	var scan func(*rod.Page, string, []proto.DOMBackendNodeID, int) error
	scan = func(page *rod.Page, doc string, frames []proto.DOMBackendNodeID, initialDepth int) error {
		ax, err := (proto.AccessibilityGetFullAXTree{FrameID: page.FrameID}).Call(page)
		if err != nil {
			return err
		}
		byID := map[proto.AccessibilityAXNodeID]*proto.AccessibilityAXNode{}
		for _, n := range ax.Nodes {
			byID[n.NodeID] = n
		}
		pointers := pointerControls(dom, ax.Nodes, hidden)
		layoutGroups := inferredLayoutGroups(dom, ax.Nodes, hidden)
		layoutContexts := layoutGroupContexts(ax.Nodes, layoutGroups, hidden)
		treeStart := len(snap.Tree)
		layoutMarks := map[int]proto.DOMBackendNodeID{}
		visited := map[proto.AccessibilityAXNodeID]bool{}
		contextCache := map[proto.AccessibilityAXNodeID]string{}
		names := map[string]int{}
		labels := map[proto.DOMBackendNodeID]map[string]bool{}
		for _, n := range ax.Nodes {
			role, name := axString(n.Role), axString(n.Name)
			if (scope == nil || len(frames) > len(t.agentFrameChain) || scope[n.BackendDOMNodeID]) && !n.Ignored && !hidden[n.BackendDOMNodeID] && actionableRole(role) && name != "" {
				names[role+"\x00"+name]++
				nativeLabelSources(n, labels)
			}
		}
		for backend, pointer := range pointers {
			if pointer.Kind == "label" && (scope == nil || (scope[backend] && scope[pointer.Target])) {
				labels[pointer.Target] = map[string]bool{pointer.Name: true}
			}
		}
		var walk func(*proto.AccessibilityAXNode, int, string)
		walk = func(n *proto.AccessibilityAXNode, depth int, namedAncestor string) {
			if n == nil || visited[n.NodeID] {
				return
			}
			visited[n.NodeID] = true
			role, name := axString(n.Role), axString(n.Name)
			// Explicitly authored unnamed groups can carry card or form boundaries.
			// Keep them when they have descendants, rather than flattening their contents.
			authoredGroup := role == "group" && len(n.ChildIDs) > 0 && semanticAttr(domIndex[n.BackendDOMNodeID], dom.Strings, "role") == "group" && meaningfulAuthoredGroup(n, byID, hidden)
			keep := (scope == nil || len(frames) > len(t.agentFrameChain) || scope[n.BackendDOMNodeID]) && !hidden[n.BackendDOMNodeID] && !n.Ignored && (keepRole(role, name) || authoredGroup)
			pointer := pointers[n.BackendDOMNodeID]
			if scope != nil && len(frames) <= len(t.agentFrameChain) && (!scope[n.BackendDOMNodeID] || !scope[pointer.Target]) {
				pointer = pointerEvidence{}
			}
			if pointer.Kind != "" && (scope == nil || len(frames) > len(t.agentFrameChain) || scope[n.BackendDOMNodeID]) {
				keep = true
			}
			if role == "StaticText" && (name == "" || strings.Contains(namedAncestor, name) || redundantNativeLabel(domIndex[n.BackendDOMNodeID], name, labels)) {
				keep = false
			}
			if role == "StaticText" && keep && !full {
				if len(name) > textBudget {
					keep = false
					snap.Truncated = true
				} else {
					textBudget -= len(name)
				}
			}
			if keep {
				node := contracts.TreeNode{Role: compactRole(role), Name: name, Depth: depth}
				if pointer.Kind != "" {
					node.Role = "clickable"
					node.Name = pointer.Name
					node.Disabled = pointer.Disabled
					node.Checked = pointer.Checked
					if pointer.Kind == "label" {
						node.Hint = "visible label for native " + role + "; use click"
						if pointer.Disabled {
							node.Role = role
							node.Hint = "visible label; native input disabled"
						}
					} else {
						node.Hint = "browser-confirmed pointer control; no native role"
					}
				}
				if (actionableRole(role) || pointer.Kind != "") && n.BackendDOMNodeID != 0 && !(pointer.Kind != "" && pointer.Disabled) {
					node.Selector = refSelector(doc, n, frames, itemContext(n, byID, contextCache), layoutContexts[layoutGroups[n.BackendDOMNodeID]], pointer)
					// The existing batched DOM snapshot already contains attributes.
					// No JS evaluation or CDP request per element is needed for hints.
					if pointer.Kind == "" {
						node.Hint = controlHint(n, names[role+"\x00"+name] > 1, byID, hidden, domIndex[n.BackendDOMNodeID], dom.Strings)
					} else if pointer.Kind == "pointer" {
						if hint := contextualHint(n, byID, hidden); hint != "" {
							node.Hint += "; in: " + hint
						}
					}
					id := t.agentIDs[node.Selector]
					if id == 0 {
						id = agentRefSequence.Add(1)
					}
					nextIDs[node.Selector] = id
					node.ID = fmt.Sprintf("%d-%d", epoch, id)
					if role == "textbox" || role == "searchbox" || role == "combobox" || role == "spinbutton" {
						node.Value = axString(n.Value)
					}
				}
				var states []string
				for _, prop := range n.Properties {
					v := axString(prop.Value)
					switch string(prop.Name) {
					case "disabled":
						node.Disabled = v == "true"
					case "checked":
						node.Checked = v == "true"
						if v == "mixed" {
							states = append(states, "checked=mixed")
						}
					case "selected":
						node.Selected = v == "true"
					case "expanded":
						if v != "" {
							states = append(states, "expanded="+v)
						}
					case "required", "readonly", "focused", "invalid", "pressed":
						if v == "true" {
							states = append(states, string(prop.Name))
						}
					case "level":
						if role == "heading" && v != "" {
							states = append(states, "level="+v)
						}
					}
				}
				node.State = strings.Join(states, ",")
				if scope == nil && node.Role != "iframe" {
					if key := layoutGroups[n.BackendDOMNodeID]; key != 0 {
						layoutMarks[len(snap.Tree)-treeStart] = key
					}
				}
				snap.Tree = append(snap.Tree, node)
				if node.Role == "iframe" {
					at := len(snap.Tree) - 1
					if len(frames) < 4 && n.BackendDOMNodeID != 0 {
						child, frameErr := frameByBackend(page, n.BackendDOMNodeID)
						if frameErr == nil {
							childDoc, e := documentIdentity(child)
							if e == nil {
								chain := append(append([]proto.DOMBackendNodeID(nil), frames...), n.BackendDOMNodeID)
								if err := scan(child, childDoc, chain, depth+1); err == nil {
									return
								}
								snap.Tree = snap.Tree[:at+1]
							}
						}
					}
					snap.Tree[at].Name += " (frame contents unavailable)"
				}
				depth++
				if pointer.Kind != "" {
					namedAncestor = pointer.Name
				} else if aggregatesText(role) {
					namedAncestor = name
				} else {
					namedAncestor = ""
				}
				if node.Value != "" {
					namedAncestor += " " + node.Value
				}
			}
			for _, child := range n.ChildIDs {
				walk(byID[child], depth, namedAncestor)
			}
		}
		for _, n := range ax.Nodes {
			if n.ParentID == "" {
				walk(n, initialDepth, "")
			}
		}
		if len(layoutMarks) > 0 {
			grouped := addLayoutGroups(snap.Tree[treeStart:], layoutMarks)
			snap.Tree = append(snap.Tree[:treeStart], grouped...)
		}
		return nil
	}
	if err := scan(page, doc, append([]proto.DOMBackendNodeID(nil), t.agentFrameChain...), 0); err != nil {
		return contracts.Snapshot{}, err
	}
	end, err = documentIdentity(page)
	if err != nil || end != doc {
		return contracts.Snapshot{}, fmt.Errorf("document changed during snapshot; call snapshot again")
	}
	t.agentIDs = nextIDs
	return snap, nil
}

func frameByBackend(page *rod.Page, backend proto.DOMBackendNodeID) (*rod.Page, error) {
	node, err := (proto.DOMResolveNode{BackendNodeID: backend}).Call(page)
	if err != nil || node == nil || node.Object == nil {
		return nil, fmt.Errorf("frame unavailable")
	}
	el, err := page.ElementFromObject(node.Object)
	if err != nil {
		return nil, err
	}
	return el.Frame()
}

// The layout snapshot stores styles by index and nodes in parent-first order.
func hiddenAXNodes(dom *proto.DOMSnapshotCaptureSnapshotResult) map[proto.DOMBackendNodeID]bool {
	result := map[proto.DOMBackendNodeID]bool{}
	if dom == nil {
		return result
	}
	for _, d := range dom.Documents {
		if d.Nodes == nil || d.Layout == nil {
			continue
		}
		nodes := d.Nodes
		hidden := make([]bool, len(nodes.BackendNodeID))
		opacity := make([]bool, len(hidden))
		for i, idx := range d.Layout.NodeIndex {
			if idx < 0 || idx >= len(hidden) || i >= len(d.Layout.Styles) {
				continue
			}
			styles := d.Layout.Styles[i]
			for j, sid := range styles {
				if int(sid) < 0 || int(sid) >= len(dom.Strings) {
					continue
				}
				v := dom.Strings[sid]
				if j == 0 && v == "0" {
					opacity[idx] = true
				}
				if j == 1 && (v == "hidden" || v == "collapse") {
					hidden[idx] = true
				}
			}
		}
		for i, id := range nodes.BackendNodeID {
			if i < len(nodes.ParentIndex) {
				p := nodes.ParentIndex[i]
				if p >= 0 && p < i && opacity[p] {
					opacity[i] = true
				}
			}
			if hidden[i] || opacity[i] {
				result[id] = true
			}
		}
	}
	return result
}

func scopeBackendNodes(dom *proto.DOMSnapshotCaptureSnapshotResult, root proto.DOMBackendNodeID) map[proto.DOMBackendNodeID]bool {
	result := map[proto.DOMBackendNodeID]bool{}
	for _, d := range dom.Documents {
		if d.Nodes == nil {
			continue
		}
		nodes := d.Nodes
		for i, id := range nodes.BackendNodeID {
			if id == root {
				result[id] = true
				continue
			}
			if i < len(nodes.ParentIndex) {
				p := nodes.ParentIndex[i]
				if p >= 0 && p < i && result[nodes.BackendNodeID[p]] {
					result[id] = true
				}
			}
		}
	}
	return result
}

func (t *CDPTab) resolveAgentRef(ctx context.Context, identifier string) (*rod.Element, error) {
	return t.resolveAgentRefMode(ctx, identifier, true)
}

func (t *CDPTab) resolveAgentRefForRead(ctx context.Context, identifier string) (*rod.Element, error) {
	return t.resolveAgentRefMode(ctx, identifier, false)
}

func (t *CDPTab) resolveAgentRefMode(ctx context.Context, identifier string, actionable bool) (*rod.Element, error) {
	stale := func() (*rod.Element, error) {
		return nil, fmt.Errorf("snapshot reference is stale or not actionable; call snapshot again")
	}
	data, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(identifier, contracts.AgentRefPrefix))
	if err != nil {
		return stale()
	}
	var r agentRef
	if json.Unmarshal(data, &r) != nil || r.Backend == 0 {
		return stale()
	}
	if r.PointerKind == "" && !actionableRole(r.Role) {
		return stale()
	}
	if len(r.Frames) < len(t.agentFrameChain) {
		return stale()
	}
	for i, id := range t.agentFrameChain {
		if r.Frames[i] != id {
			return stale()
		}
	}
	if _, e := t.agentPage(ctx); e != nil {
		return stale()
	}
	page := t.Page.Context(ctx)
	for _, backend := range r.Frames {
		page, err = frameByBackend(page, backend)
		if err != nil {
			return stale()
		}
	}
	doc, err := documentIdentity(page)
	if err != nil || doc != r.Document {
		return stale()
	}
	var nodes []*proto.AccessibilityAXNode
	if r.Context != "" || r.LayoutContext != "" || r.PointerKind != "" {
		ax, e := (proto.AccessibilityGetFullAXTree{FrameID: page.FrameID}).Call(page)
		err = e
		if ax != nil {
			nodes = ax.Nodes
		}
	} else {
		ax, e := (proto.AccessibilityGetPartialAXTree{BackendNodeID: r.Backend, FetchRelatives: false}).Call(page)
		err = e
		if ax != nil {
			nodes = ax.Nodes
		}
	}
	if err != nil || len(nodes) == 0 {
		return stale()
	}
	if r.LayoutContext != "" || r.PointerKind != "" {
		dom, e := (proto.DOMSnapshotCaptureSnapshot{ComputedStyles: pointerStyles}).Call(page)
		if e != nil {
			return stale()
		}
		hidden := hiddenAXNodes(dom)
		if r.LayoutContext != "" {
			groups := inferredLayoutGroups(dom, nodes, hidden)
			contexts := layoutGroupContexts(nodes, groups, hidden)
			if contexts[groups[r.Backend]] != r.LayoutContext {
				return stale()
			}
		}
		if r.PointerKind != "" {
			e := pointerControls(dom, nodes, hidden)[r.Backend]
			if e.Kind != r.PointerKind || e.Name != r.PointerName || e.Target != r.PointerTarget || e.Disabled {
				return stale()
			}
		}
	}
	valid := false
	for _, n := range nodes {
		if n.BackendDOMNodeID == r.Backend && !n.Ignored && axString(n.Role) == r.Role && axString(n.Name) == r.Name {
			if r.Context != "" {
				byID := map[proto.AccessibilityAXNodeID]*proto.AccessibilityAXNode{}
				for _, node := range nodes {
					byID[node.NodeID] = node
				}
				if itemContext(n, byID, map[proto.AccessibilityAXNodeID]string{}) != r.Context {
					return stale()
				}
			}
			valid = true
			break
		}
	}
	if !valid {
		return stale()
	}
	targetBackend := r.Backend
	if r.PointerKind != "" {
		targetBackend = r.PointerTarget
	}
	node, err := (proto.DOMResolveNode{BackendNodeID: targetBackend}).Call(page)
	if err != nil || node == nil || node.Object == nil {
		return stale()
	}
	el, err := page.ElementFromObject(node.Object)
	if err != nil {
		return stale()
	}
	if !actionable {
		return el, nil
	}
	if r.PointerKind == "label" {
		enabled, e := el.Eval(`()=> this.tagName==='LABEL' && !!this.control && this.control.isConnected && !this.control.matches(':disabled') && !this.control.closest('[aria-disabled="true"],[inert],[aria-hidden="true"]')`)
		if e != nil || enabled == nil || !enabled.Value.Bool() {
			return stale()
		}
	}
	visible, err := el.Eval(`() => {
  if (!this.isConnected || this.ownerDocument !== document || !this.getClientRects().length) return false;
  for (let n=this; n; n=n.parentElement || n.getRootNode().host) {
   if (n.inert || n.getAttribute('aria-hidden') === 'true' || n.getAttribute('aria-disabled') === 'true') return false;
   const s=getComputedStyle(n);
   if (s.opacity === '0' || s.display === 'none') return false;
   if (n === this && (s.visibility === 'hidden' || s.visibility === 'collapse')) return false;
  }
  return true;
 }`)
	if err != nil || visible == nil || !visible.Value.Bool() {
		return stale()
	}
	return el, nil
}
