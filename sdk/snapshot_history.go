package openwebhands

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// SnapshotHistory keeps bounded observation baselines for one agent session.
type SnapshotHistory struct {
	mu    sync.Mutex
	delta map[string]snapshotBaseline
}

type snapshotBaseline struct {
	Tree, URL string
	Revision  int
	Refs      map[string]string
}

var treeRefLine = regexp.MustCompile(`(?m)^\s*\[([0-9]+-[0-9]+)\]\s*(.*)$`)

func refsOf(tree string) map[string]string {
	refs := map[string]string{}
	for _, match := range treeRefLine.FindAllStringSubmatch(tree, -1) {
		refs[match[1]] = match[2]
	}
	for _, line := range strings.Split(tree, "\n") {
		if match := AgentCLIRef.FindStringSubmatch(line); match != nil {
			refs[match[1]] = strings.TrimSpace(line)
		}
	}
	return refs
}

// Structural delta over one previous tree per tab/format/scope. A large
// change, missing baseline or URL change returns the full tree.
func (s *SnapshotHistory) Delta(key, tree, url string, force bool) map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.delta == nil {
		s.delta = map[string]snapshotBaseline{}
	}
	if len(s.delta) >= 32 {
		if _, ok := s.delta[key]; !ok {
			for k := range s.delta {
				delete(s.delta, k)
				break
			}
		}
	}
	prior, exists := s.delta[key]
	refs := refsOf(tree)
	revision := prior.Revision + 1
	s.delta[key] = snapshotBaseline{Tree: tree, URL: url, Revision: revision, Refs: refs}
	if !exists || force || prior.URL != url {
		return map[string]any{"kind": "full", "revision": revision, "tree": tree}
	}
	if prior.Tree == tree {
		s.delta[key] = prior
		return map[string]any{"kind": "unchanged", "revision": prior.Revision, "baseRevision": prior.Revision}
	}
	a, b := strings.Split(prior.Tree, "\n"), strings.Split(tree, "\n")
	start := 0
	for start < len(a) && start < len(b) && a[start] == b[start] {
		start++
	}
	endA, endB := len(a), len(b)
	for endA > start && endB > start && a[endA-1] == b[endB-1] {
		endA--
		endB--
	}
	lines := append([]string{}, b[start:endB]...)
	// Sending a large replacement isn't useful compression.
	if len(strings.Join(lines, "\n")) > len(tree)*3/4 {
		return map[string]any{"kind": "full", "revision": revision, "tree": tree}
	}
	changes := []map[string]any{}
	keys := make([]string, 0, len(refs)+len(prior.Refs))
	seen := map[string]bool{}
	for id := range refs {
		keys = append(keys, id)
		seen[id] = true
	}
	for id := range prior.Refs {
		if !seen[id] {
			keys = append(keys, id)
		}
	}
	sort.Strings(keys)
	for _, id := range keys {
		old, was := prior.Refs[id]
		now, is := refs[id]
		switch {
		case was && !is:
			changes = append(changes, map[string]any{"op": "remove", "ref": id})
		case !was && is:
			changes = append(changes, map[string]any{"op": "add", "ref": id, "value": now})
		case was && is && old != now:
			changes = append(changes, map[string]any{"op": "replace", "ref": id, "value": now})
		}
	}
	return map[string]any{"kind": "delta", "revision": revision, "baseRevision": prior.Revision, "changes": changes, "treeChange": map[string]any{"startLine": start, "deleteCount": endA - start, "lines": lines}}
}

// FormatSnapshotChange presents an exact structural replacement as readable lines.
func FormatSnapshotChange(observation map[string]any) string {
	switch observation["kind"] {
	case "full":
		if tree, ok := observation["tree"].(string); ok {
			return tree
		}
		if tree, ok := observation["snapshot"].(string); ok {
			return tree
		}
	case "unchanged":
		return fmt.Sprintf("No page changes (revision %v)", observation["revision"])
	case "delta":
		change, ok := observation["treeChange"].(map[string]any)
		if !ok {
			return "Page changed. Take a full snapshot."
		}
		var lines []string
		switch v := change["lines"].(type) {
		case []string:
			lines = v
		case []any:
			for _, line := range v {
				if s, ok := line.(string); ok {
					lines = append(lines, s)
				}
			}
		}
		out := []string{fmt.Sprintf("Page changes (revision %v → %v; replace %v lines at zero-based line %v):", observation["baseRevision"], observation["revision"], change["deleteCount"], change["startLine"])}
		for _, line := range lines {
			out = append(out, "+ "+line)
		}
		return strings.Join(out, "\n")
	}
	return "Page observation unavailable."
}

// ResetPrefix discards baselines when a tab or frame changes.
func (s *SnapshotHistory) ResetPrefix(prefix string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key := range s.delta {
		if strings.HasPrefix(key, prefix) {
			delete(s.delta, key)
		}
	}
}
