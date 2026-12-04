package mapper

import (
	"fmt"
	"strings"
)

// Turning a node into a sentence a person would say: role, name, state, and what
// it will do if used.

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
