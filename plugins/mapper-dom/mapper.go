// Package dommapper turns a page into a list of actions, in one script.
//
// One evaluation, one round trip: the script walks the DOM, computes an absolute
// XPath for every interactive element it keeps, and returns the lot as JSON. The
// alternative — a CDP call per element — costs a network hop each and turns a
// 200-control page into 200 round trips.
//
// It is a plugin behind contracts.Snapshotter, so a different strategy (the
// accessibility tree, a vision model, a cache) is a different module rather than
// a flag threaded through everything.
package dommapper

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

// Mapper is the snapshot strategy: the DOM, read once.
type Mapper struct{}

// New returns the mapper. It holds no state, so one instance serves every tab.
func New() *Mapper { return &Mapper{} }

// Init satisfies kernel.Plugin. The mapper needs nothing from the dependency set
// — the tab arrives with each call — and saying so is cheaper than pretending it
// has wiring.
func (m *Mapper) Start(ctx context.Context) error { return nil }
func (m *Mapper) Stop(ctx context.Context) error  { return nil }

// DefaultMax is how many elements one snapshot keeps. A page with more controls
// than this is a page where a caller needs to scope the look, not read 2,000
// rows it cannot act on.
const DefaultMax = 400

// Snapshot implements contracts.Snapshotter.
func (m *Mapper) Snapshot(ctx context.Context, tab contracts.Tab, opts contracts.SnapshotOptions) (contracts.Snapshot, error) {
	if tab == nil {
		return contracts.Snapshot{}, fmt.Errorf("no tab to snapshot")
	}
	max := opts.Max
	if max <= 0 {
		max = DefaultMax
	}
	if opts.Full {
		// A caller who asks for everything gets everything: the caps exist to keep a
		// page affordable, and that is the caller's trade to make.
		max = 1 << 30
	}
	ignore := opts.Ignore
	if ignore == nil {
		ignore = []string{}
	}

	args, err := json.Marshal(map[string]any{
		"root":   opts.Root,
		"ignore": ignore,
		"max":    max,
		"full":   opts.Full,
	})
	if err != nil {
		return contracts.Snapshot{}, fmt.Errorf("snapshot options: %w", err)
	}

	raw, err := tab.Eval(ctx, strings.Replace(snapshotJS, "__OPTS__", string(args), 1))
	if err != nil {
		return contracts.Snapshot{}, fmt.Errorf("read the page: %w", err)
	}
	if strings.TrimSpace(raw) == "" {
		return contracts.Snapshot{}, fmt.Errorf("read the page: empty snapshot")
	}

	var page rawSnapshot
	if err := json.Unmarshal([]byte(raw), &page); err != nil {
		return contracts.Snapshot{}, fmt.Errorf("parse the snapshot: %w", err)
	}

	snap := contracts.Snapshot{
		URL:       page.URL,
		Title:     page.Title,
		Text:      page.Text,
		Truncated: page.Truncated,
		Frames:    page.Frames,
		Shadows:   page.Shadows,
	}
	for _, e := range page.Elements {
		el := contracts.SnapshotElement{
			Selector: e.Selector,
			Role:     e.Role,
			Tag:      e.Tag,
			Type:     e.Type,
			Name:     e.Name,
			Value:    e.Value,
			Disabled: e.Disabled,
			Checked:  e.Checked,
			Methods:  methodsFor(e.Role, e.Tag, e.Type),
		}
		el.Description = describe(el)
		snap.Elements = append(snap.Elements, el)
		if len(el.Methods) == 0 {
			continue
		}
		snap.Actions = append(snap.Actions, contracts.Action{
			Selector:    el.Selector,
			Description: el.Description,
			Method:      el.Methods[0],
			Arguments:   []string{},
		})
	}
	for i, n := range page.Tree {
		snap.Tree = append(snap.Tree, contracts.TreeNode{
			ID:       fmt.Sprintf("0-%d", i+1),
			Role:     n.Role,
			Name:     n.Name,
			Depth:    n.Depth,
			Selector: n.Selector,
			Checked:  n.Checked,
			Selected: n.Selected,
			Disabled: n.Disabled,
			Value:    n.Value,
			Box:      n.Box,
			Covered:  n.Covered,
			State:    n.State,
		})
	}
	m.deepMerge(ctx, tab, &snap, max)
	return snap, nil
}

// deepMerge adds the controls the top-document walk cannot see: those inside
// iframes (cross-origin included) and open shadow roots.
//
// A login form inside an iframe is not an edge case — it is how most payment and
// sign-in flows are built — so a snapshot that only reads the top document
// describes a page the agent cannot actually act on.
func (m *Mapper) deepMerge(ctx context.Context, tab contracts.Tab, snap *contracts.Snapshot, max int) {
	if snap.Frames == 0 && snap.Shadows == 0 {
		return
	}
	scanner, ok := tab.(contracts.DeepScanner)
	if !ok {
		return
	}
	deep, err := scanner.DeepScan(ctx)
	if err != nil {
		// Report nothing rather than a half-truth: the top document is already
		// described, and a failed scan is not a page with no frames.
		return
	}
	inserted := make(map[string]int)
	seen := make(map[string]bool, len(snap.Elements))
	for _, e := range snap.Elements {
		seen[strings.ToLower(e.Role+"\x00"+e.Name)] = true
	}
	for _, d := range deep {
		if !buried(d.Path) {
			continue // already in the top document, and already described
		}
		// Hang it under the iframe it came from, the way their tree nests a
		// frame's contents instead of listing them at the end.
		if d.Frame != "" && d.Name != "" {
			if at, ok := treeIndexOf(snap.Tree, d.Frame); ok {
				offset := 1 + inserted[d.Frame]
				inserted[d.Frame] = offset
				snap.Tree = insertNode(snap.Tree, at+offset, contracts.TreeNode{
					Role:     d.Role,
					Name:     d.Name,
					Depth:    snap.Tree[at].Depth + 1,
					Selector: contracts.EncodeDeep(d.Path),
				})
			}
		}
		key := strings.ToLower(d.Role + "\x00" + d.Name)
		if seen[key] {
			continue
		}
		if len(snap.Elements) >= max {
			snap.Truncated = true
			break
		}
		seen[key] = true
		el := contracts.SnapshotElement{
			Selector: contracts.EncodeDeep(d.Path),
			Role:     d.Role,
			Name:     d.Name,
			Methods:  methodsFor(d.Role, "", ""),
		}
		el.Description = describe(el)
		if d.Context != "" {
			el.Description += " in " + d.Context
		}
		snap.Elements = append(snap.Elements, el)
		if len(el.Methods) == 0 {
			continue
		}
		snap.Actions = append(snap.Actions, contracts.Action{
			Selector:    el.Selector,
			Description: el.Description,
			Method:      el.Methods[0],
		})
	}
}

// buried reports whether a deep path needs frames or shadow roots to reach, and
// is therefore something the top-document walk missed.
func buried(p contracts.DeepPath) bool {
	if len(p.Frames) > 0 {
		return true
	}
	for _, step := range p.Steps {
		if step.T == "s" {
			return true
		}
	}
	return false
}

type rawSnapshot struct {
	URL       string       `json:"url"`
	Title     string       `json:"title"`
	Viewport  []int        `json:"viewport"`
	Scroll    []int        `json:"scroll"`
	Text      string       `json:"text"`
	Elements  []rawElement `json:"elements"`
	Truncated bool         `json:"truncated"`
	// Frames and Shadows say whether this page has anything the top document
	// walk cannot see. When both are zero the deep scan is skipped entirely,
	// which is the common case and the reason it stays cheap.
	Frames  int           `json:"frames"`
	Shadows int           `json:"shadows"`
	Tree    []rawTreeNode `json:"tree"`
}

type rawTreeNode struct {
	Role     string `json:"role"`
	Name     string `json:"name"`
	Depth    int    `json:"depth"`
	Selector string `json:"selector"`
	Checked  bool   `json:"checked"`
	Selected bool   `json:"selected"`
	Value    string `json:"value"`
	Box      []int  `json:"box"`
	Covered  string `json:"covered"`
	State    string `json:"state"`
	Disabled bool   `json:"disabled"`
}

type rawElement struct {
	Selector string `json:"selector"`
	Role     string `json:"role"`
	Tag      string `json:"tag"`
	Type     string `json:"type"`
	Name     string `json:"name"`
	Value    string `json:"value"`
	Disabled bool   `json:"disabled"`
	Checked  bool   `json:"checked"`
}

// methodsFor says what the page will actually respond to. It is deliberately a
// list with the most likely verb first: the first entry becomes the Action's
// method, and the rest are what a caller may override to.
func methodsFor(role, tag, typ string) []string {
	switch role {
	case "button", "link", "menuitem", "menuitemcheckbox", "menuitemradio", "tab", "option":
		return []string{"click"}
	case "checkbox", "radio", "switch":
		return []string{"click", "check"}
	case "combobox", "listbox":
		return []string{"select"}
	case "textbox", "searchbox", "spinbutton":
		return []string{"fill", "type"}
	case "slider":
		return []string{"fill"}
	}
	switch tag {
	case "a", "button", "summary":
		return []string{"click"}
	case "select":
		return []string{"select"}
	case "textarea":
		return []string{"fill", "type"}
	case "input":
		switch typ {
		case "checkbox", "radio":
			return []string{"click", "check"}
		case "submit", "button", "reset", "image":
			return []string{"click"}
		case "file":
			return []string{"upload"}
		default:
			return []string{"fill", "type"}
		}
	}
	return nil
}

// describe is the line a caller reads to choose between two similar elements:
// the role a person would name it by, and what it says.
func describe(e contracts.SnapshotElement) string {
	role := e.Role
	if role == "" {
		role = e.Tag
	}
	if role == "" {
		role = "element"
	}
	name := e.Name
	if len(name) > 80 {
		name = name[:80]
	}
	if name == "" {
		if e.Type != "" && e.Type != "text" {
			return fmt.Sprintf("%s[type=%s]", role, e.Type)
		}
		return role
	}
	return fmt.Sprintf("%s %q", role, name)
}

// snapshotJS is the whole snapshot: one evaluation, one result.
//
// It starts with "function" on purpose — the driver passes a script that begins
// that way straight to the evaluator as a callable, and wraps anything else as an
// expression. __OPTS__ is replaced with the JSON options before it is sent.
const snapshotJS = `function () {
  const opts = __OPTS__;
  const FULL = !!opts.full;
  const MAX = FULL ? 1e9 : (opts.max > 0 ? opts.max : 400);
  // Nothing is cut when the caller asked for the whole page: no name sliced, no
  // tree capped, no text shortened.
  const cap = (t, n) => (FULL ? (t || "") : (t || "").length > n ? (t || "").slice(0, n) : (t || ""));
  const ignore = opts.ignore || [];
  const out = [];
  let truncated = false;

  const squeeze = (s) => (s || "").replace(/[ \t\u00a0]+/g, " ").replace(/\s*\n\s*/g, "\n").replace(/\n{3,}/g, "\n\n").trim();
  const norm = (s) => (s || "").replace(/\s+/g, " ").trim();

  const xpathOf = (el) => {
    const parts = [];
    let node = el;
    while (node && node.nodeType === 1) {
      let i = 1;
      let sib = node.previousElementSibling;
      while (sib) { if (sib.nodeName === node.nodeName) i++; sib = sib.previousElementSibling; }
      parts.unshift(node.nodeName.toLowerCase() + "[" + i + "]");
      node = node.parentElement;
    }
    return "/" + parts.join("/");
  };

  const visible = (el) => {
    if (!el.getClientRects || el.getClientRects().length === 0) return false;
    const st = getComputedStyle(el);
    return st.visibility !== "hidden" && st.display !== "none" && st.opacity !== "0";
  };

  const roleOf = (el) => {
    const r = el.getAttribute && el.getAttribute("role");
    if (r) return r;
    const t = el.tagName.toLowerCase();
    if (t === "a") return "link";
    if (t === "button") return "button";
    if (t === "select") return "combobox";
    if (t === "textarea") return "textbox";
    if (t === "summary") return "button";
    if (t === "input") {
      const ty = (el.type || "text").toLowerCase();
      if (ty === "checkbox") return "checkbox";
      if (ty === "radio") return "radio";
      if (ty === "submit" || ty === "button" || ty === "reset" || ty === "image" || ty === "file") return "button";
      if (ty === "range") return "slider";
      return "textbox";
    }
    return "";
  };

  const labelOf = (el) => {
    const attr = (n) => (el.getAttribute ? el.getAttribute(n) : null);
    const al = attr("aria-label");
    if (al) return norm(al);
    const lb = attr("aria-labelledby");
    if (lb) {
      const t = lb.split(/\s+/).map((id) => document.getElementById(id)).filter(Boolean).map((n) => n.innerText || "").join(" ");
      if (norm(t)) return norm(t);
    }
    const ph = attr("placeholder");
    if (ph) return norm(ph);
    const alt = attr("alt");
    if (alt) return norm(alt);
    const title = attr("title");
    if (title) return norm(title);
    if (el.id) {
      try {
        const lab = document.querySelector('label[for="' + el.id.replace(/["\\]/g, "\\$&") + '"]');
        if (lab && norm(lab.innerText)) return norm(lab.innerText);
      } catch (e) {}
    }
    const wrap = el.closest && el.closest("label");
    if (wrap && norm(wrap.innerText)) return norm(wrap.innerText);
    if (el.tagName === "INPUT" && el.value && /submit|button|reset/i.test(el.type || "")) return norm(el.value);
    const t = norm(el.innerText);
    if (t) return cap(t, 80);
    if (typeof el.value === "string" && el.value) return norm(el.value);
    return "";
  };

  const interactive = (el) => {
    const t = el.tagName.toLowerCase();
    if (["a", "button", "input", "select", "textarea", "summary", "option"].indexOf(t) >= 0) return true;
    if (el.isContentEditable) return true;
    const r = el.getAttribute && el.getAttribute("role");
    if (r && ["button", "link", "textbox", "checkbox", "radio", "combobox", "menuitem", "menuitemcheckbox", "menuitemradio", "tab", "option", "switch", "searchbox", "slider", "spinbutton", "listbox"].indexOf(r) >= 0) return true;
    if (el.hasAttribute && (el.hasAttribute("onclick") || el.hasAttribute("tabindex") || el.hasAttribute("contenteditable"))) return true;
    return false;
  };

  let scope = document.body || document.documentElement;
  if (opts.root) {
    try {
      const r = document.evaluate(opts.root, document, null, XPathResult.FIRST_ORDERED_NODE_TYPE, null);
      if (r.singleNodeValue) scope = r.singleNodeValue;
    } catch (e) { scope = null; }
  }

  let shadows = 0;
  if (scope && scope.querySelectorAll) {
    const all = scope.querySelectorAll("*");
    for (const el of all) {
      if (el.shadowRoot) shadows++;
      if (out.length >= MAX) { truncated = true; break; }
      let skip = false;
      for (const sel of ignore) {
        try { if (el.closest(sel)) { skip = true; break; } } catch (e) {}
      }
      if (skip) continue;
      if (!interactive(el)) continue;
      if (!visible(el)) continue;
      out.push({
        selector: xpathOf(el),
        role: roleOf(el),
        tag: el.tagName.toLowerCase(),
        type: (el.type || "").toLowerCase(),
        name: labelOf(el),
        value: (typeof el.value === "string" ? el.value : ""),
        disabled: !!(el.disabled || (el.getAttribute && el.getAttribute("aria-disabled") === "true")),
        checked: !!el.checked
      });
    }
  }

  // The tree: the page as a reader would hear it, one line per node, in
  // document order. Every line carries the id a caller acts with.
  const TREE_MAX = FULL ? 1e9 : 600;
  const tree = [];
  const landmarks = {
    nav: "navigation", main: "main", header: "banner", footer: "contentinfo",
    aside: "complementary", form: "form", dialog: "dialog", section: "region",
    article: "article", table: "table", ul: "", ol: "", li: ""
  };
  const headingTags = { h1: 1, h2: 1, h3: 1, h4: 1, h5: 1, h6: 1 };
  const ownText = (el, max) => {
    const t = norm(el.textContent || "");
    return cap(t, max);
  };
  const treeRole = (el) => {
    const tag = el.tagName.toLowerCase();
    if (headingTags[tag]) return "heading";
    if (landmarks[tag] !== undefined && landmarks[tag] !== "") {
      if (tag === "section" && !el.getAttribute("aria-label") && !el.getAttribute("aria-labelledby")) return "";
      if (tag === "form" && !el.getAttribute("aria-label") && !el.getAttribute("aria-labelledby")) return "form";
      return landmarks[tag];
    }
    if (tag === "img") return el.getAttribute("alt") ? "img" : "";
    if (tag === "iframe" || tag === "frame") return "iframe";
    // A row or a list item is the unit a person reads: the cells belong to it, and
    // the button in it only means something next to the text it sits with.
    if (tag === "tr") return "row";
    if (tag === "li") return "listitem";
    // Prose. Without this a page reads as buttons floating in a void, and an agent
    // has to screenshot to find out what the buttons are for.
    if (tag === "p" || tag === "blockquote" || tag === "figcaption" || tag === "dd" || tag === "pre") return "text";
    if (interactive(el)) return roleOf(el) || tag;
    return "";
  };
  const treeName = (el, role) => {
    const al = el.getAttribute && el.getAttribute("aria-label");
    if (al) return norm(al);
    if (role === "heading") return ownText(el, 80);
    if (role === "img") return cap(norm(el.getAttribute("alt") || ""), 80);
    if (role === "iframe") return cap(norm(el.getAttribute("title") || el.getAttribute("src") || ""), 120);
    if (role === "navigation" || role === "main" || role === "banner" || role === "contentinfo" ||
        role === "complementary" || role === "region" || role === "form" || role === "dialog" || role === "article") {
      const h = el.querySelector("h1,h2,h3,h4,h5,h6,legend,caption");
      return h ? ownText(h, 60) : "";
    }
    if (role === "row" || role === "listitem") {
      // Cells joined, so one line says what the row is: "INV-002 · ₹8,500 · Unpaid".
      // Cells that hold a control are left out: the control is the next line, and
      // repeating its label in the row would say the same thing twice.
      const cells = Array.from(el.querySelectorAll(":scope > td, :scope > th"))
        .filter((c) => !c.querySelector("button,a,input,select,textarea"));
      const text = cells.length
        ? cells.map((c) => ownText(c, 40)).filter(Boolean).join(" · ")
        : ownText(el, 90);
      return cap(norm(text), 120);
    }
    if (role === "text") return cap(norm(FULL ? ownText(el, 1e9) : ownText(el, 120)), 140);
    if (role === "table") {
      // A table's name is its caption, never every cell it contains: the cells are
      // the page, not the label.
      const caption = el.querySelector("caption");
      return caption ? ownText(caption, 60) : "";
    }
    return cap(labelOf(el), 120);
  };
  // What a screenshot would have told you, without the screenshot: where the node
  // is, how big it is, and whether something is sitting on top of it.
  const boxOf = (el) => {
    try {
      const r = el.getBoundingClientRect();
      if (!r || (!r.width && !r.height)) return null;
      return [Math.round(r.x + scrollX), Math.round(r.y + scrollY), Math.round(r.width), Math.round(r.height)];
    } catch (e) { return null; }
  };
  const coveredBy = (el) => {
    try {
      const r = el.getBoundingClientRect();
      if (!r || !r.width || !r.height) return "";
      const x = r.x + r.width / 2, y = r.y + r.height / 2;
      if (y < 0 || y > innerHeight || x < 0 || x > innerWidth) return "off-screen";
      const top = document.elementFromPoint(x, y);
      if (!top || top === el || el.contains(top) || top.contains(el)) return "";
      let label = top.tagName.toLowerCase();
      if (top.id) label += "#" + top.id;
      else if (typeof top.className === "string" && top.className.trim()) label += "." + top.className.trim().split(/\s+/)[0];
      return label;
    } catch (e) { return ""; }
  };
  const stateOf = (el) => {
    const out = [];
    if (el.checked) out.push("checked");
    if (el.getAttribute && el.getAttribute("aria-expanded") === "true") out.push("expanded");
    if (el.required || (el.getAttribute && el.getAttribute("aria-required") === "true")) out.push("required");
    if (el.readOnly) out.push("readonly");
    if (el.getAttribute && el.getAttribute("aria-invalid") === "true") out.push("invalid");
    if (el === document.activeElement) out.push("focused");
    return out.join(",");
  };

  const treeEls = [];
  if (scope && scope.querySelectorAll) {
    for (const el of scope.querySelectorAll("*")) {
      if (treeEls.length >= TREE_MAX) break;
      const role = treeRole(el);
      if (!role) continue;
      const name = treeName(el, role);
      // A row or a paragraph with no text is structure without meaning; the line
      // would cost tokens and say nothing.
      if ((role === "row" || role === "listitem" || role === "text") && !name) continue;
      treeEls.push({ el: el, role: role, name: name });
    }
  }
  // Indent by the tree's own nesting, not the DOM's: a page wrapped in six divs
  // would otherwise print a tree six levels deep that says nothing.
  const treeIndex = new Map();
  treeEls.forEach((node, i) => treeIndex.set(node.el, i));
  for (const node of treeEls) {
    let depth = 0;
    let p = node.el.parentElement;
    while (p) {
      const pi = treeIndex.get(p);
      if (pi !== undefined) { depth = treeEls[pi].depth + 1; break; }
      p = p.parentElement;
    }
    node.depth = depth;
    const el = node.el;
    const actionable = !!el.tagName && (interactive(el) || node.role === "button" || node.role === "link");
    tree.push({
      role: node.role,
      name: node.name,
      depth: depth,
      selector: xpathOf(el),
      checked: !!el.checked,
      selected: (el.getAttribute && el.getAttribute("aria-selected") === "true") || !!(el.selected),
      disabled: !!(el.disabled || (el.getAttribute && el.getAttribute("aria-disabled") === "true")),
      // Only for things a person can act on: geometry on every container is noise.
      box: actionable ? boxOf(el) : null,
      covered: actionable ? coveredBy(el) : "",
      state: actionable ? stateOf(el) : "",
      value: (typeof el.value === "string" && el.value && el.value.length < 120) ? el.value : ""
    });
  }

  let text = "";
  try { text = cap(squeeze((document.body && document.body.innerText) || ""), 4000); } catch (e) {}

  return JSON.stringify({
    url: location.href,
    title: document.title,
    viewport: [innerWidth, innerHeight],
    scroll: [Math.round(scrollX), Math.round(scrollY)],
    text: text,
    elements: out,
    truncated: truncated,
    frames: document.querySelectorAll("iframe,frame").length,
    shadows: shadows,
    tree: tree
  });
}`

// treeIndexOf finds the node whose selector is this one.
func treeIndexOf(tree []contracts.TreeNode, selector string) (int, bool) {
	for i, node := range tree {
		if node.Selector == selector {
			return i, true
		}
	}
	return 0, false
}

// insertNode puts a node at an index, keeping the order of everything else.
func insertNode(tree []contracts.TreeNode, at int, node contracts.TreeNode) []contracts.TreeNode {
	if at < 0 {
		at = 0
	}
	if at > len(tree) {
		at = len(tree)
	}
	tree = append(tree, contracts.TreeNode{})
	copy(tree[at+1:], tree[at:])
	tree[at] = node
	return tree
}

// AgentView delegates to the native driver's safe live-reference tree. No
// transport can fall back to a lossy positional DOM snapshot on failure.
func (m *Mapper) AgentView(ctx context.Context, tab contracts.Tab, full bool, selector string) (contracts.Snapshot, error) {
	p, ok := tab.(contracts.AgentSnapshotter)
	if !ok {
		return contracts.Snapshot{}, fmt.Errorf("driver does not support safe agent snapshots")
	}
	if strings.TrimSpace(selector) == "" {
		return p.AgentSnapshot(ctx, full)
	}
	scoped, ok := tab.(interface {
		AgentSnapshotScoped(context.Context, bool, string) (contracts.Snapshot, error)
	})
	if !ok {
		return contracts.Snapshot{}, fmt.Errorf("driver does not support CSS scoped snapshots")
	}
	return scoped.AgentSnapshotScoped(ctx, full, selector)
}
