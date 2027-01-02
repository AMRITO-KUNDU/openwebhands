package browser

import (
	"crypto/sha256"
	"fmt"
	"hash"
	"strings"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/go-rod/rod/lib/proto"
)

// A layout group is presentation evidence, not an invented ARIA role or an
// action target. Use repeated sibling containers only when their visible AX
// descendants contain a named link and independent facts. Never guess product
// labels, prices or actions from CSS names, URLs, or page-specific selectors.
type layoutEvidence struct{ links, facts, native int }

func inferredLayoutGroups(dom *proto.DOMSnapshotCaptureSnapshotResult, ax []*proto.AccessibilityAXNode, hidden map[proto.DOMBackendNodeID]bool) map[proto.DOMBackendNodeID]proto.DOMBackendNodeID {
	out := map[proto.DOMBackendNodeID]proto.DOMBackendNodeID{}
	if dom == nil {
		return out
	}
	direct := map[proto.DOMBackendNodeID]layoutEvidence{}
	nativeRoots := map[proto.DOMBackendNodeID]bool{}
	for _, n := range ax {
		if n.Ignored || hidden[n.BackendDOMNodeID] || n.BackendDOMNodeID == 0 {
			continue
		}
		r, name := axString(n.Role), axString(n.Name)
		e := direct[n.BackendDOMNodeID]
		switch r {
		case "link":
			if name != "" {
				e.links++
			}
		case "StaticText":
			if name != "" {
				e.facts++
			}
		case "article", "listitem", "row", "group":
			// A native or authored group is preferable to layout inference.
			nativeRoots[n.BackendDOMNodeID] = true
		}
		direct[n.BackendDOMNodeID] = e
	}
	for _, d := range dom.Documents {
		if d.Nodes == nil || d.Layout == nil {
			continue
		}
		nodes := d.Nodes
		count := len(nodes.BackendNodeID)
		if len(nodes.ParentIndex) < count || len(nodes.NodeName) < count {
			continue
		}
		evidence := make([]layoutEvidence, count)
		for i, id := range nodes.BackendNodeID {
			evidence[i] = direct[id]
		}
		for i := count - 1; i >= 0; i-- {
			p := nodes.ParentIndex[i]
			if p < 0 || p >= i {
				continue
			}
			evidence[p].links += evidence[i].links
			evidence[p].facts += evidence[i].facts

		}
		// Native feature lists nested within a visually repeated card should not
		// erase that outer card boundary. Prefer native structures only when
		// they already carry an actual linked item and independent facts.
		for i := count - 1; i >= 0; i-- {
			if nativeRoots[nodes.BackendNodeID[i]] && evidence[i].links > 0 && evidence[i].facts >= 2 {
				evidence[i].native++
			}
			p := nodes.ParentIndex[i]
			if p >= 0 && p < i {
				evidence[p].native += evidence[i].native
			}
		}
		// Bounds come from the already captured Chromium layout, not a separate
		// script or screenshot. Reject zero-size and tiny decorative containers.
		visibleBox := make([]bool, count)
		for j, i := range d.Layout.NodeIndex {
			if i < 0 || i >= count || j >= len(d.Layout.Bounds) {
				continue
			}
			b := d.Layout.Bounds[j]
			if len(b) >= 4 && b[2] >= 48 && b[3] >= 32 {
				visibleBox[i] = true
			}
		}
		type siblingKey struct {
			parent int
			class  string
		}
		peers := map[siblingKey][]int{}
		for i, id := range nodes.BackendNodeID {
			p := nodes.ParentIndex[i]
			if p < 0 || p >= i || id == 0 || hidden[id] || !visibleBox[i] {
				continue
			}
			idx := int(nodes.NodeName[i])
			if idx < 0 || idx >= len(dom.Strings) || !strings.EqualFold(dom.Strings[idx], "DIV") {
				continue
			}
			n := semanticDOM{document: d, index: i}
			if semanticAttr(n, dom.Strings, "role") != "" {
				continue
			}
			e := evidence[i]
			if e.native > 0 || e.links == 0 || e.facts < 2 || e.links > 12 {
				continue
			}
			key := siblingKey{p, semanticAttr(n, dom.Strings, "class")}
			peers[key] = append(peers[key], i)
		}
		candidate := make([]bool, count)
		for _, siblings := range peers {
			if len(siblings) < 2 {
				continue
			}
			for _, i := range siblings {
				candidate[i] = true
			}
		}
		// A row of cards is not itself a card. Keep only the deepest independent
		// repeated containers; retain all other content in its original hierarchy.
		hasNested := make([]bool, count)
		for i := count - 1; i >= 0; i-- {
			p := nodes.ParentIndex[i]
			if p >= 0 && p < i && (candidate[i] || hasNested[i]) {
				hasNested[p] = true
			}
		}
		inherited := make([]proto.DOMBackendNodeID, count)
		for i, id := range nodes.BackendNodeID {
			p := nodes.ParentIndex[i]
			if p >= 0 && p < i {
				inherited[i] = inherited[p]
			}
			if candidate[i] && !hasNested[i] {
				inherited[i] = id
			}
			if inherited[i] != 0 {
				out[id] = inherited[i]
			}
		}
	}
	return out
}

// An authored unnamed group is useful when it relates actions or independent
// facts, but a one-word badge or one visual label is not a new section.
func meaningfulAuthoredGroup(n *proto.AccessibilityAXNode, byID map[proto.AccessibilityAXNodeID]*proto.AccessibilityAXNode, hidden map[proto.DOMBackendNodeID]bool) bool {
	actions, facts := 0, 0
	seen := map[proto.AccessibilityAXNodeID]bool{}
	stack := append([]proto.AccessibilityAXNodeID(nil), n.ChildIDs...)
	for len(stack) > 0 && len(seen) < 160 {
		id := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		x := byID[id]
		if x == nil || seen[id] || hidden[x.BackendDOMNodeID] {
			continue
		}
		seen[id] = true
		role, name := axString(x.Role), axString(x.Name)
		if !x.Ignored && name != "" {
			if actionableRole(role) {
				actions++
			}
			if role == "StaticText" {
				facts++
			}
		}
		if actions >= 2 || (actions >= 1 && facts >= 2) || facts >= 4 {
			return true
		}
		stack = append(stack, x.ChildIDs...)
	}
	return false
}

// Bind inferred-card actions to the same observed DOM container and visible
// identity/facts. Recycling a generic button in a different card must not
// silently retarget it. The digest is private reference metadata, not output.
func layoutGroupContexts(ax []*proto.AccessibilityAXNode, groups map[proto.DOMBackendNodeID]proto.DOMBackendNodeID, hidden map[proto.DOMBackendNodeID]bool) map[proto.DOMBackendNodeID]string {
	hashes := map[proto.DOMBackendNodeID]hash.Hash{}
	for _, n := range ax {
		key := groups[n.BackendDOMNodeID]
		if key == 0 || n.Ignored || hidden[n.BackendDOMNodeID] {
			continue
		}
		role, name := axString(n.Role), axString(n.Name)
		if name == "" || (role != "link" && role != "heading" && role != "StaticText") {
			continue
		}
		h := hashes[key]
		if h == nil {
			h = sha256.New()
			fmt.Fprintf(h, "%d", key)
			hashes[key] = h
		}
		fmt.Fprintf(h, "|%s:%q", role, name)
	}
	out := map[proto.DOMBackendNodeID]string{}
	for key, h := range hashes {
		out[key] = fmt.Sprintf("%x", h.Sum(nil))
	}
	return out
}

// Materialize only contiguous runs of visible AX nodes belonging to the same
// DOM container. All original nodes and refs survive; synthetic groups are
// deliberately non-actionable, and native semantics remain unchanged.
func addLayoutGroups(tree []contracts.TreeNode, marks map[int]proto.DOMBackendNodeID) []contracts.TreeNode {
	if len(marks) == 0 {
		return tree
	}
	out := make([]contracts.TreeNode, 0, len(tree)+len(marks)/3)
	for i := 0; i < len(tree); {
		key := marks[i]
		j := i + 1
		if key != 0 {
			for j < len(tree) && marks[j] == key {
				j++
			}
		}
		if key != 0 && j-i >= 3 {
			base := tree[i].Depth
			for k := i + 1; k < j; k++ {
				if tree[k].Depth < base {
					base = tree[k].Depth
				}
			}
			out = append(out, contracts.TreeNode{Role: "group", Name: "Repeated item (layout)", Depth: base})
			for k := i; k < j; k++ {
				n := tree[k]
				n.Depth++
				out = append(out, n)
			}
		} else {
			out = append(out, tree[i:j]...)
		}
		i = j
	}
	return out
}
