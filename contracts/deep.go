package contracts

import (
	"context"
	"encoding/json"
	"strings"
)

// DeepPrefix marks a handle that addresses an element through iframes and/or
// shadow roots, not just the top document.
const DeepPrefix = "deep:"

// DeepStep is one hop inside a frame: into a shadow root, or to the element.
type DeepStep struct {
	// T is the hop kind: "s" enter a shadow root, "e" the final element.
	T string `json:"t"`
	// S is a CSS selector relative to the current root.
	S string `json:"s"`
}

// DeepPath addresses an element that lives inside one or more iframes and/or
// shadow roots.
//
// Frames are descended at the CDP level, so they work cross-origin — where
// `contentDocument` is null and a script in the parent cannot reach in. Steps
// are resolved by script within the final frame.
type DeepPath struct {
	Frames []string   `json:"frames,omitempty"`
	Steps  []DeepStep `json:"steps,omitempty"`
}

// DeepElement is an interactive element found at some depth, with the path that
// reaches it again.
type DeepElement struct {
	Role string   `json:"role"`
	Name string   `json:"name"`
	Path DeepPath `json:"path"`
	// Context is the enclosing landmark a person would name to tell this element
	// from an identical one elsewhere — the form, section or dialog it sits in.
	Context string `json:"context,omitempty"`
	// Frame is the absolute XPath of the top-most frame element this came from,
	// so a tree can hang the element under the iframe it belongs to.
	Frame string `json:"frame,omitempty"`
}

// EncodeDeep renders a path as a handle identifier.
func EncodeDeep(p DeepPath) string {
	b, _ := json.Marshal(p)
	return DeepPrefix + string(b)
}

// DecodeDeep parses a deep handle identifier, reporting whether it is one.
func DecodeDeep(identifier string) (DeepPath, bool) {
	if !strings.HasPrefix(identifier, DeepPrefix) {
		return DeepPath{}, false
	}
	var p DeepPath
	if err := json.Unmarshal([]byte(strings.TrimPrefix(identifier, DeepPrefix)), &p); err != nil {
		return DeepPath{}, false
	}
	return p, true
}

// DeepScanner is implemented by a driver that can see into iframes and shadow
// roots. The mapper asks for it through a type assertion, so a driver without it
// still works — it just describes the top document only.
type DeepScanner interface {
	DeepScan(ctx context.Context) ([]DeepElement, error)
}
