package browser

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// Accessibility queries: role and name, and the state the browser reports.
//
// The states are the ones a person can see without clicking — checked, pressed,
// selected, expanded, disabled — plus a heading's level. They are read from the
// accessibility tree, which is where the browser has already decided what they
// mean; recomputing them from attributes gets aria-* and native controls wrong in
// the same places a screen reader does not.

// findByAXQuery resolves an accessibility query to an element.
func (t *CDPTab) findByAXQuery(ctx context.Context, q contracts.AXQuery) (*rod.Element, error) {
	page := t.Page.Context(ctx)
	tree, err := (proto.AccessibilityGetFullAXTree{}).Call(page)
	if err != nil {
		return nil, fmt.Errorf("reading native accessibility tree: %w", err)
	}

	wantName := strings.Join(strings.Fields(q.Name), " ")
	nth := q.Nth
	if nth < 1 {
		nth = 1
	}
	matched := 0
	for _, node := range tree.Nodes {
		if node.Ignored || node.Role == nil || node.Name == nil || node.BackendDOMNodeID == 0 {
			continue
		}
		if q.Role != "" && q.Role != "*" && node.Role.Value.Str() != q.Role {
			continue
		}
		got := strings.Join(strings.Fields(node.Name.Value.Str()), " ")
		if wantName != "" {
			if q.Exact {
				if got != wantName {
					continue
				}
			} else if !strings.Contains(strings.ToLower(got), strings.ToLower(wantName)) {
				continue
			}
		}
		if !stateMatches(node, "checked", q.Checked) ||
			!stateMatches(node, "pressed", q.Pressed) ||
			!stateMatches(node, "selected", q.Selected) ||
			!stateMatches(node, "expanded", q.Expanded) {
			continue
		}
		// Disabled is the one state whose absence means false: a control that
		// never reports it is enabled.
		if q.Disabled != nil {
			disabled, _ := axBool(node, "disabled")
			if disabled != *q.Disabled {
				continue
			}
		}
		if q.Level != nil {
			level, ok := axNumber(node, "level")
			if !ok || level != float64(*q.Level) {
				continue
			}
		}
		matched++
		if matched != nth {
			continue
		}
		resolved, err := (proto.DOMResolveNode{BackendNodeID: node.BackendDOMNodeID}).Call(page)
		if err != nil {
			return nil, fmt.Errorf("resolving native accessibility node: %w", err)
		}
		if resolved == nil || resolved.Object == nil {
			return nil, fmt.Errorf("native accessibility node has no DOM object")
		}
		el, err := page.ElementFromObject(resolved.Object)
		if err != nil {
			return nil, fmt.Errorf("wrapping native accessibility node: %w", err)
		}
		return el.Timeout(defaultActionTimeout), nil
	}
	return nil, fmt.Errorf("no accessibility element with role=%q name=%q states=%s (found %d)",
		q.Role, q.Name, describeStates(q), matched)
}

// stateMatches applies one tri-state filter: a wanted value must be reported, and
// an absent state does not match false.
func stateMatches(node *proto.AccessibilityAXNode, name string, want *bool) bool {
	if want == nil {
		return true
	}
	got, ok := axBool(node, name)
	if !ok {
		return false
	}
	return got == *want
}

func axProperty(node *proto.AccessibilityAXNode, name string) (*proto.AccessibilityAXValue, bool) {
	for _, p := range node.Properties {
		if p.Name == proto.AccessibilityAXPropertyName(name) && p.Value != nil {
			return p.Value, true
		}
	}
	return nil, false
}

func axBool(node *proto.AccessibilityAXNode, name string) (bool, bool) {
	value, ok := axProperty(node, name)
	if !ok {
		return false, false
	}
	switch v := value.Value.Val().(type) {
	case bool:
		return v, true
	case string:
		if v == "true" {
			return true, true
		}
		if v == "false" {
			return false, true
		}
	}
	return false, false
}

func axNumber(node *proto.AccessibilityAXNode, name string) (float64, bool) {
	value, ok := axProperty(node, name)
	if !ok {
		return 0, false
	}
	switch v := value.Value.Val().(type) {
	case float64:
		return v, true
	case int:
		return float64(v), true
	case string:
		n, err := strconv.ParseFloat(v, 64)
		return n, err == nil
	}
	return 0, false
}

func describeStates(q contracts.AXQuery) string {
	parts := []string{}
	add := func(name string, v *bool) {
		if v != nil {
			parts = append(parts, name+"="+strconv.FormatBool(*v))
		}
	}
	add("checked", q.Checked)
	add("pressed", q.Pressed)
	add("selected", q.Selected)
	add("expanded", q.Expanded)
	add("disabled", q.Disabled)
	if q.Level != nil {
		parts = append(parts, "level="+strconv.Itoa(*q.Level))
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, ",")
}
