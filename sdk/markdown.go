package openwebhands

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Markdown renders a snapshot tree as the page it describes.
//
// The tree format is exact and cheap; this is the same information shaped like a
// document, because an agent reading headings, lists and links understands a page
// faster than one reading an indented outline. Every actionable line keeps its id,
// so the markdown can be read *and* acted on: [Pay now](id:0-15).
//
// It takes the formatted tree rather than the nodes, so it works on any tree —
// including one a caller stored yesterday.
func Markdown(tree string) string {
	nodes := parseTree(tree)
	var out []string
	emit := func(lines ...string) { out = append(out, lines...) }

	for i := 0; i < len(nodes); i++ {
		n := nodes[i]
		switch n.role {
		case "heading":
			level := n.depth + 1
			if level > 6 {
				level = 6
			}
			emit("", strings.Repeat("#", level)+" "+n.name, "")

		case "text":
			emit(n.name, "")

		case "row", "listitem":
			// The row and the control in it are one line, the way a person reads a
			// table: the invoice, then the button that pays it.
			line := "- " + n.name
			for i+1 < len(nodes) && nodes[i+1].depth > n.depth {
				child := nodes[i+1]
				if child.role != "button" && child.role != "link" {
					break
				}
				line += " — [" + child.name + "](id:" + child.id + ")"
				i++
			}
			emit(line)

		case "button", "link":
			// Siblings share a line, the way a nav bar or a row of buttons reads.
			parts := []string{"[" + n.name + "](id:" + n.id + ")"}
			for i+1 < len(nodes) && nodes[i+1].role == n.role && nodes[i+1].depth == n.depth {
				i++
				parts = append(parts, "["+nodes[i].name+"](id:"+nodes[i].id+")")
			}
			sep := " "
			if n.role == "link" {
				sep = " · "
			}
			emit(strings.Join(parts, sep), "")

		case "textbox", "searchbox", "checkbox", "radio", "combobox", "slider", "switch", "tab", "spinbutton", "listbox", "menuitem", "menuitemcheckbox", "menuitemradio", "treeitem", "scrollbar":
			// A control block starts a paragraph of its own when it follows a list.
			if len(out) > 0 && strings.HasPrefix(out[len(out)-1], "- ") {
				emit("")
			}
			line := "`" + n.role + "` " + n.name
			if n.id != "" {
				line += " (id:" + n.id + ")"
			}
			if n.facts != "" {
				line += " " + n.facts
			}
			emit(line)

		case "option":
			// part of its select, not a line of its own

		case "table":
			if n.name != "" {
				emit("", "**"+n.name+"**", "")
			}

		case "img":
			emit("", "!["+n.name+"]", "")

		case "iframe":
			emit("", "[embedded frame: "+n.name+"]", "")

		default:
			// A landmark is a heading only when it says something the heading inside
			// it does not already say.
			if n.name == "" || nextHeadingName(nodes, i) == n.name {
				continue
			}
			emit("", "**"+n.name+"**", "")
		}
	}
	return tidy(out)
}

// CLITree draws the tree the way a terminal draws one — box characters, one node
// per line — so a page reads like the output of `tree` rather than an indented
// outline. The ids stay, because this is still a thing to act on.
func CLITree(tree string) string {
	nodes := parseTree(tree)
	lastAt := map[int]bool{}
	var b strings.Builder
	for i, n := range nodes {
		last := isLastChild(nodes, i)
		lastAt[n.depth] = last
		var prefix strings.Builder
		for d := 0; d < n.depth; d++ {
			if lastAt[d] {
				prefix.WriteString("   ")
			} else {
				prefix.WriteString("│  ")
			}
		}
		if last {
			prefix.WriteString("└─ ")
		} else {
			prefix.WriteString("├─ ")
		}
		line := n.role
		if n.name != "" {
			line += ": " + n.name
		}
		if n.facts != "" {
			line += " " + n.facts
		}
		if n.id != "" {
			fmt.Fprintf(&b, "%s[%s] %s\n", prefix.String(), n.id, line)
		} else {
			fmt.Fprintf(&b, "%s%s\n", prefix.String(), line)
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// isLastChild reports whether the next node at this depth comes after a shallower
// one, which is what decides between └─ and ├─.
func isLastChild(nodes []treeNode, i int) bool {
	for j := i + 1; j < len(nodes); j++ {
		if nodes[j].depth < nodes[i].depth {
			return true
		}
		if nodes[j].depth == nodes[i].depth {
			return false
		}
	}
	return true
}

type treeNode struct {
	id    string
	role  string
	name  string
	facts string
	depth int
}

var treeLine = regexp.MustCompile(`^(\s*)(?:\[([0-9]+-[0-9]+)\]\s*)?([a-zA-Z]+)(?::\s*(.*))?$`)

func parseTreeNode(line string) (treeNode, bool) {
	m := treeLine.FindStringSubmatch(line)
	if m == nil {
		return treeNode{}, false
	}
	name, facts := splitFacts(strings.TrimSpace(m[4]))
	return treeNode{
		depth: len(m[1]) / 2,
		id:    m[2],
		role:  m[3],
		name:  name,
		facts: facts,
	}, true
}

// splitFacts separates a node's name from what a screenshot would have said about
// it: size and position, the value a field holds, its state, and anything covering
// it. The document renders the name; the tree renders both.
//
// A row's own text is joined with " · " too, so " · " only counts as a fact when
// what follows is geometry or a covering element.
func splitFacts(name string) (string, string) {
	cut := len(name)
	if i := strings.Index(name, " = "); i >= 0 && i < cut {
		cut = i
	}
	if i := strings.Index(name, " · "); i >= 0 && i < cut {
		// " · " is four bytes: the dot is two. Slicing by three skipped the dot
		// and made every geometry suffix look like a name.
		rest := name[i+len(" · "):]
		if strings.HasPrefix(rest, "covered by ") || isGeometry(rest) {
			cut = i
		}
	}
	if i := strings.Index(name, " ["); i >= 0 && i < cut && isFlagList(name[i+2:]) {
		cut = i
	}
	return strings.TrimSpace(name[:cut]), strings.TrimSpace(name[cut:])
}

// isGeometry reports whether s starts with a size and position, as in "67×21@187,255".
func isGeometry(s string) bool {
	if s == "" || s[0] < '0' || s[0] > '9' {
		return false
	}
	return strings.Contains(s, "×") && strings.Contains(s, "@")
}

// isFlagList reports whether s is a bracketed list of the states a control can be in.
func isFlagList(s string) bool {
	if !strings.HasPrefix(s, "[") {
		return false
	}
	end := strings.Index(s, "]")
	if end < 0 {
		return false
	}
	for _, flag := range strings.Split(s[1:end], ",") {
		switch flag {
		case "disabled", "checked", "selected", "required", "readonly", "invalid", "focused", "expanded", "pressed":
		default:
			return false
		}
	}
	return true
}

func parseTree(tree string) []treeNode {
	var nodes []treeNode
	for _, line := range strings.Split(tree, "\n") {
		if n, ok := parseTreeNode(line); ok {
			nodes = append(nodes, n)
		}
	}
	return nodes
}

// nextHeadingName is the first heading after this node, at any depth.
func nextHeadingName(nodes []treeNode, from int) string {
	for i := from + 1; i < len(nodes); i++ {
		if nodes[i].role == "heading" {
			return nodes[i].name
		}
	}
	return ""
}

// tidy collapses the blank runs the emitters leave behind and trims the edges.
func tidy(lines []string) string {
	var out []string
	for _, line := range lines {
		if line == "" && len(out) > 0 && out[len(out)-1] == "" {
			continue
		}
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// MarkdownWithIDs is Markdown with the id-to-XPath map appended, for a caller that
// wants the durable path of each id without a second call.
func MarkdownWithIDs(tree string, xpaths map[string]string) string {
	out := Markdown(tree)
	if len(xpaths) == 0 {
		return out
	}
	ids := make([]string, 0, len(xpaths))
	for id := range xpaths {
		ids = append(ids, id)
	}
	sortIDs(ids)
	var b strings.Builder
	b.WriteString(out)
	b.WriteString("\n\n---\n\n")
	for _, id := range ids {
		fmt.Fprintf(&b, "- `%s` → `%s`\n", id, xpaths[id])
	}
	return strings.TrimRight(b.String(), "\n")
}

// sortIDs orders "0-9" before "0-10", which a string sort does not.
func sortIDs(ids []string) {
	rank := func(id string) (int, int) {
		parts := strings.SplitN(id, "-", 2)
		first, _ := strconv.Atoi(parts[0])
		second := 0
		if len(parts) > 1 {
			second, _ = strconv.Atoi(parts[1])
		}
		return first, second
	}
	for i := 1; i < len(ids); i++ {
		for j := i; j > 0; j-- {
			ai, ac := rank(ids[j-1])
			bi, bc := rank(ids[j])
			if ai > bi || (ai == bi && ac > bc) {
				ids[j-1], ids[j] = ids[j], ids[j-1]
			}
		}
	}
}
