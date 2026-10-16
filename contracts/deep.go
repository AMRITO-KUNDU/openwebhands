package contracts

import (
	"encoding/json"
	"strings"
)

// DeepPrefix marks a handle that addresses an element through iframes and/or
// shadow roots, not just the top document.
const DeepPrefix = "deep:"

// DeepStep is one hop in a deep locator path.
type DeepStep struct {
	// T is the hop kind: "f" enter an iframe, "s" enter a shadow root, "e" the
	// final element.
	T string `json:"t"`
	// S is a CSS selector relative to the current root.
	S string `json:"s"`
}

// EncodeDeep renders a step path as a handle identifier.
func EncodeDeep(steps []DeepStep) string {
	b, _ := json.Marshal(steps)
	return DeepPrefix + string(b)
}

// DecodeDeep parses a deep handle identifier, reporting whether it is one.
func DecodeDeep(identifier string) ([]DeepStep, bool) {
	if !strings.HasPrefix(identifier, DeepPrefix) {
		return nil, false
	}
	var steps []DeepStep
	if err := json.Unmarshal([]byte(strings.TrimPrefix(identifier, DeepPrefix)), &steps); err != nil {
		return nil, false
	}
	return steps, true
}
