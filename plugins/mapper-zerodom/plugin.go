package mapper

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	browser "agentbrowser/plugins/browser-lightpanda"
	"agentbrowser/contracts"
	"github.com/go-rod/rod"
)

// interactiveRoles defines which element roles/tags are considered interactive.
var interactiveRoles = map[string]bool{
	"button": true, "link": true, "textbox": true, "checkbox": true,
	"radio": true, "combobox": true, "menuitem": true, "tab": true,
	"switch": true, "slider": true, "searchbox": true,
	"a": true, "input": true, "textarea": true, "select": true,
}

// pinchtabElement represents an element from PinchTab's /snapshot endpoint.
type pinchtabElement struct {
	Ref     string `json:"ref"`
	Role    string `json:"role"`
	Name    string `json:"name"`
	Text    string `json:"text"`
	Tag     string `json:"tag"`
	Checked bool   `json:"checked"`
	Value   string `json:"value"`
}

// pinchtabSnapshotResponse represents the response from PinchTab /snapshot.
type pinchtabSnapshotResponse struct {
	URL      string            `json:"url"`
	Title    string            `json:"title"`
	Elements []pinchtabElement `json:"elements"`
}

// ZeroDOMMapper implements contracts.PageMapper.
type ZeroDOMMapper struct {
	PinchTabURL  string
	HandleMap    map[string]string
	PinchtabRefs map[string]bool
	httpClient   *http.Client

	// Stable refs: an element identity maps to a ref that persists across Map
	// calls, so an agent's refs stay valid until the element disappears. Refs are
	// scoped to a page: they reset when the URL changes, so a fresh page starts
	// at 1 and recipes are deterministic.
	refByKey map[string]string
	nextRef  int
	lastURL  string
}

// NewZeroDOMMapper creates a new ZeroDOMMapper.
func NewZeroDOMMapper(pinchtabURL string) *ZeroDOMMapper {
	return &ZeroDOMMapper{
		PinchTabURL:  pinchtabURL,
		HandleMap:    make(map[string]string),
		PinchtabRefs: make(map[string]bool),
		httpClient:   &http.Client{Timeout: 30 * time.Second},
		refByKey:     make(map[string]string),
	}
}

// refFor returns the stable ref for an element identity, assigning a new one on
// first sight. Refs survive re-renders and repeated Map calls.
func (m *ZeroDOMMapper) refFor(key string) string {
	if r, ok := m.refByKey[key]; ok {
		return r
	}
	m.nextRef++
	r := fmt.Sprintf("%d", m.nextRef)
	m.refByKey[key] = r
	return r
}

// syncPage resets the ref namespace when the page changes, so refs are stable
// within a page but start at 1 on a new one.
func (m *ZeroDOMMapper) syncPage(url string) {
	if url == m.lastURL {
		return
	}
	for k := range m.refByKey {
		delete(m.refByKey, k)
	}
	m.nextRef = 0
	m.lastURL = url
}

// deepScanJS walks the document, every open shadow root and every same-origin
// iframe, and returns interactive elements with a re-resolvable step path. This
// is what lets the mapper see past the top document (Article I, extended).
const deepScanJS = `() => {
	const tags = new Set(['a','button','input','select','textarea','option']);
	const roles = new Set(['button','link','textbox','checkbox','radio','combobox','menuitem','tab','switch','searchbox','slider','spinbutton']);
	const norm = s => (s || '').trim().replace(/\s+/g, ' ');
	const cssPath = el => {
		const parts = [];
		while (el && el.nodeType === 1) {
			const tag = el.tagName.toLowerCase();
			let i = 1, s = el.previousElementSibling;
			while (s) { if (s.tagName === el.tagName) i++; s = s.previousElementSibling; }
			parts.unshift(tag + ':nth-of-type(' + i + ')');
			el = el.parentElement;
		}
		return parts.join(' > ');
	};
	const out = [];
	const walk = (root, steps, depth) => {
		if (depth > 6 || out.length >= 80) return;
		let els;
		try { els = root.querySelectorAll('*'); } catch (e) { return; }
		for (const el of els) {
			if (out.length >= 80) return;
			const tag = el.tagName.toLowerCase();
			const role = el.getAttribute('role') || tag;
			const name = norm(el.getAttribute('aria-label') || el.value || el.textContent || '');
			if ((tags.has(tag) || roles.has(role)) && name) {
				out.push({ role: role, name: name, steps: steps.concat([{ t: 'e', s: cssPath(el) }]) });
			}
			if (el.shadowRoot) walk(el.shadowRoot, steps.concat([{ t: 's', s: cssPath(el) }]), depth + 1);
			if (tag === 'iframe') {
				try { const d = el.contentDocument; if (d) walk(d, steps.concat([{ t: 'f', s: cssPath(el) }]), depth + 1); } catch (e) {}
			}
		}
	};
	walk(document, [], 0);
	return JSON.stringify(out);
}`

type deepElem struct {
	Role  string               `json:"role"`
	Name  string               `json:"name"`
	Steps []contracts.DeepStep `json:"steps"`
}

// deepScan returns every interactive element reachable through shadow roots and
// same-origin iframes, each with a step path that can be re-resolved later.
func (m *ZeroDOMMapper) deepScan(ctx context.Context, tab contracts.Tab) ([]deepElem, error) {
	raw, err := tab.Eval(ctx, deepScanJS)
	if err != nil {
		return nil, err
	}
	if raw == "" {
		return nil, nil
	}
	var out []deepElem
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, fmt.Errorf("parsing deep scan: %w", err)
	}
	return out, nil
}

// Find searches the page for elements matching query and returns them with
// stable refs. by is "text" (default), "regex" or "role". It is a locator
// primitive: it reports what matches and never decides which to use — that
// choice belongs to the caller (Article XIII). It sees into shadow roots and
// same-origin iframes.
func (m *ZeroDOMMapper) Find(ctx context.Context, tab contracts.Tab, query, by string) ([]contracts.Element, error) {
	if by == "" {
		by = "text"
	}
	all, err := m.deepScan(ctx, tab)
	if err != nil {
		return nil, err
	}
	var re *regexp.Regexp
	if by == "regex" {
		re, err = regexp.Compile("(?i)" + query)
		if err != nil {
			return nil, fmt.Errorf("bad regex: %w", err)
		}
	}
	out := make([]contracts.Element, 0, 8)
	for _, d := range all {
		var hit bool
		switch by {
		case "role":
			hit = d.Role == query
		case "regex":
			hit = re.MatchString(d.Name)
		default:
			hit = strings.Contains(d.Name, query)
		}
		if !hit {
			continue
		}
		ref := m.refFor(d.Name)
		m.HandleMap[ref] = contracts.EncodeDeep(d.Steps)
		m.PinchtabRefs[ref] = true
		out = append(out, contracts.Element{Handle: ref, Role: d.Role, Name: d.Name})
		if len(out) >= 25 {
			break
		}
	}
	return out, nil
}

// reset clears the shared maps in place. Action plugins hold a reference to
// these maps, so they must be mutated, never reallocated.
func (m *ZeroDOMMapper) reset() {
	for k := range m.HandleMap {
		delete(m.HandleMap, k)
	}
	for k := range m.PinchtabRefs {
		delete(m.PinchtabRefs, k)
	}
}

// callPinchTab calls the PinchTab /snapshot endpoint.
func (m *ZeroDOMMapper) callPinchTab(ctx context.Context, filter string, format string) (*pinchtabSnapshotResponse, error) {
	if m.PinchTabURL == "" {
		return nil, fmt.Errorf("pinchtab URL not configured")
	}
	url := fmt.Sprintf("%s/snapshot?filter=%s&format=%s", m.PinchTabURL, filter, format)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := m.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("pinchtab returned status %d", resp.StatusCode)
	}
	var result pinchtabSnapshotResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding pinchtab snapshot: %w", err)
	}
	return &result, nil
}

// Map gets interactive elements, preferring PinchTab and falling back to go-rod.
func (m *ZeroDOMMapper) Map(ctx context.Context, tab contracts.Tab) (contracts.PageState, error) {
	lightpandaTab, ok := tab.(*browser.LightpandaTab)
	if !ok {
		return contracts.PageState{}, fmt.Errorf("tab is not a LightpandaTab")
	}
	if err := lightpandaTab.Ensure(ctx); err != nil {
		return contracts.PageState{}, err
	}
	if u, err := lightpandaTab.URL(ctx); err == nil {
		m.syncPage(u)
	}

	snapshot, err := m.callPinchTab(ctx, "interactive", "compact")
	if err == nil && snapshot != nil {
		m.reset()
		var contractElements []contracts.Element
		for _, el := range snapshot.Elements {
			if !interactiveRoles[el.Role] && !interactiveRoles[el.Tag] {
				continue
			}
			name := el.Name
			if name == "" {
				name = el.Text
			}
			if name == "" {
				name = el.Value
			}
			if name == "" {
				continue
			}
			handleStr := m.refFor(name)
			m.HandleMap[handleStr] = el.Ref
			m.PinchtabRefs[handleStr] = true
			contractElements = append(contractElements, contracts.Element{
				Handle: handleStr,
				Role:   el.Role,
				Name:   name,
				Attrs:  map[string]string{"ref": el.Ref},
			})
		}
		return contracts.PageState{
			URL:      snapshot.URL,
			Title:    snapshot.Title,
			Elements: contractElements,
			Tokens:   estimateTokens(contractElements),
		}, nil
	}

	return m.mapWithRod(ctx, lightpandaTab)
}

// mapWithRod uses rod to extract elements as a fallback.
func (m *ZeroDOMMapper) mapWithRod(ctx context.Context, lightpandaTab *browser.LightpandaTab) (contracts.PageState, error) {
	m.reset()

	url, err := lightpandaTab.URL(ctx)
	if err != nil {
		return contracts.PageState{}, err
	}
	info, err := lightpandaTab.Page.Info()
	if err != nil {
		return contracts.PageState{}, err
	}
	title := info.Title

	elements, err := lightpandaTab.Page.Elements("*")
	if err != nil {
		return contracts.PageState{}, err
	}

	var contractElements []contracts.Element
	for _, el := range elements {
		node, err := el.Describe(0, true)
		if err != nil {
			continue
		}
		role := strings.ToLower(node.NodeName)
		tag := node.LocalName
		if !interactiveRoles[role] && !interactiveRoles[tag] {
			continue
		}
		name := getElementName(el)
		if name == "" {
			continue
		}
		xpath, err := el.GetXPath(true)
		if err != nil || xpath == "" {
			continue
		}
		handleStr := m.refFor(name)
		m.HandleMap[handleStr] = xpath
		m.PinchtabRefs[handleStr] = true

		contractElements = append(contractElements, contracts.Element{
			Handle: handleStr,
			Role:   role,
			Name:   name,
			Value:  node.NodeValue,
			Attrs:  map[string]string{"xpath": xpath},
		})
	}

	// Deep pass: elements inside shadow roots and same-origin iframes, which a
	// top-document query cannot reach.
	seen := make(map[string]bool, len(contractElements))
	for _, e := range contractElements {
		seen[e.Name] = true
	}
	if deep, derr := m.deepScan(ctx, lightpandaTab); derr == nil {
		for _, d := range deep {
			if len(d.Steps) <= 1 || seen[d.Name] {
				continue // top-level is already covered by the rod pass
			}
			seen[d.Name] = true
			h := m.refFor(d.Name)
			m.HandleMap[h] = contracts.EncodeDeep(d.Steps)
			m.PinchtabRefs[h] = true
			contractElements = append(contractElements, contracts.Element{
				Handle: h, Role: d.Role, Name: d.Name,
				Attrs: map[string]string{"deep": "true"},
			})
		}
	}

	return contracts.PageState{
		URL:      url,
		Title:    title,
		Elements: contractElements,
		Tokens:   estimateTokens(contractElements),
	}, nil
}

// estimateTokens is a rough token estimate for the flat output format
// (~4 characters per token).
func estimateTokens(elements []contracts.Element) int {
	var sb strings.Builder
	for _, e := range elements {
		sb.WriteString(fmt.Sprintf("[%s] %s '%s'\n", e.Handle, e.Role, e.Name))
	}
	return len(sb.String()) / 4
}

// getElementName extracts a human-readable name from an element.
func getElementName(el *rod.Element) string {
	for _, attr := range []string{"name", "aria-label", "placeholder", "value", "title"} {
		if v, err := el.Attribute(attr); err == nil && v != nil && *v != "" {
			return *v
		}
	}
	if text, err := el.Text(); err == nil && strings.TrimSpace(text) != "" {
		return text
	}
	return ""
}

// Read returns the page's readable text, capped at a token budget. This is what
// lets an agent understand a page well enough to decide where to go next —
// navigation, not just scraping.
func (m *ZeroDOMMapper) Read(ctx context.Context, tab contracts.Tab, opts contracts.ReadOptions) (contracts.PageContent, error) {
	lightpandaTab, ok := tab.(*browser.LightpandaTab)
	if !ok {
		return contracts.PageContent{}, fmt.Errorf("tab is not a LightpandaTab")
	}
	if err := lightpandaTab.Ensure(ctx); err != nil {
		return contracts.PageContent{}, err
	}

	url, _ := lightpandaTab.URL(ctx)
	title := ""
	if info, err := lightpandaTab.Page.Info(); err == nil && info != nil {
		title = info.Title
	}

	// Prefer the engine's native Markdown (Lightpanda's LP domain) when present —
	// no external HTML-to-Markdown step, and it reflects post-JS state.
	if md, ok := nativeMarkdown(ctx, lightpandaTab); ok && strings.TrimSpace(md) != "" {
		return fitContent(url, title, md, opts), nil
	}

	selector := "body"
	if opts.Selector != "" {
		selector = opts.Selector
	}
	el, err := lightpandaTab.Page.Element(selector)
	if err != nil {
		return contracts.PageContent{}, fmt.Errorf("reading %q: %w", selector, err)
	}
	text, err := el.Text()
	if err != nil {
		return contracts.PageContent{}, err
	}

	total := len(text)
	if opts.Offset > 0 {
		if opts.Offset >= total {
			text = ""
		} else {
			text = text[opts.Offset:]
		}
	}
	max := opts.MaxChars
	if max <= 0 {
		max = 8000
	}
	truncated := false
	if len(text) > max {
		text = text[:max]
		truncated = true
	}

	return contracts.PageContent{
		URL:        url,
		Title:      title,
		Text:       text,
		Tokens:     len(text) / 4,
		Truncated:  truncated,
		TotalChars: total,
	}, nil
}

// Snapshot returns the page's accessibility tree as compact text. Interactive
// elements get a numbered handle that browser_click/browser_fill can use (they
// resolve by role + accessible name); other named nodes are listed for context.
func (m *ZeroDOMMapper) Snapshot(ctx context.Context, tab contracts.Tab) (string, error) {
	lt, ok := tab.(*browser.LightpandaTab)
	if !ok {
		return "", fmt.Errorf("tab is not a LightpandaTab")
	}
	if err := lt.Ensure(ctx); err != nil {
		return "", err
	}
	if u, err := lt.URL(ctx); err == nil {
		m.syncPage(u)
	}
	raw, err := lt.Page.Call(ctx, string(lt.Page.SessionID), "Accessibility.getFullAXTree", map[string]any{})
	if err != nil {
		return "", fmt.Errorf("accessibility tree: %w", err)
	}
	var resp axResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return "", fmt.Errorf("parsing accessibility tree: %w", err)
	}

	m.reset()
	var sb strings.Builder
	for _, n := range resp.Nodes {
		if n.Ignored {
			continue
		}
		role := asString(n.Role.Value)
		name := asString(n.Name.Value)
		if name == "" || role == "" || role == "generic" || role == "none" || role == "InlineTextBox" {
			continue
		}
		if interactiveRoles[role] {
			h := m.refFor(name)
			m.HandleMap[h] = "ax:" + role + "|" + name
			m.PinchtabRefs[h] = true
			fmt.Fprintf(&sb, "[%s] %s '%s'\n", h, role, name)
		} else {
			fmt.Fprintf(&sb, "  %s '%s'\n", role, name)
		}
	}
	return sb.String(), nil
}

// nativeMarkdown asks the browser engine for Markdown directly (Lightpanda).
func nativeMarkdown(ctx context.Context, tab *browser.LightpandaTab) (string, bool) {
	raw, err := tab.Page.Call(ctx, string(tab.Page.SessionID), "LP.getMarkdown", map[string]any{})
	if err != nil {
		return "", false
	}
	var s string
	if json.Unmarshal(raw, &s) == nil && s != "" {
		return s, true
	}
	var obj struct {
		Markdown string `json:"markdown"`
	}
	if json.Unmarshal(raw, &obj) == nil && obj.Markdown != "" {
		return obj.Markdown, true
	}
	return "", false
}

// fitContent applies offset and the token budget to page text.
func fitContent(url, title, text string, opts contracts.ReadOptions) contracts.PageContent {
	total := len(text)
	if opts.Offset > 0 {
		if opts.Offset >= total {
			text = ""
		} else {
			text = text[opts.Offset:]
		}
	}
	max := opts.MaxChars
	if max <= 0 {
		max = 8000
	}
	truncated := false
	if len(text) > max {
		text = text[:max]
		truncated = true
	}
	return contracts.PageContent{
		URL:        url,
		Title:      title,
		Text:       text,
		Tokens:     len(text) / 4,
		Truncated:  truncated,
		TotalChars: total,
	}
}

// asString extracts a string from a CDP value union.
func asString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

type axValue struct {
	Type  string `json:"type"`
	Value any    `json:"value"`
}

type axNode struct {
	NodeID  string  `json:"nodeId"`
	Ignored bool    `json:"ignored"`
	Role    axValue `json:"role"`
	Name    axValue `json:"name"`
	Value   axValue `json:"value"`
}

type axResponse struct {
	Nodes []axNode `json:"nodes"`
}

// Diff computes the difference between two page states. Elements are identified
// by role + accessible name (stable across re-renders), not by the per-call
// handle, so the delta is meaningful between two Map calls.
func (m *ZeroDOMMapper) Diff(before, after contracts.PageState) contracts.PageDelta {
	key := func(e contracts.Element) string { return e.Role + "|" + e.Name }

	beforeSet := map[string]contracts.Element{}
	for _, e := range before.Elements {
		beforeSet[key(e)] = e
	}
	afterSet := map[string]contracts.Element{}
	for _, e := range after.Elements {
		afterSet[key(e)] = e
	}

	delta := contracts.PageDelta{FromURL: before.URL, ToURL: after.URL}
	for k, e := range afterSet {
		if _, ok := beforeSet[k]; !ok {
			delta.Added = append(delta.Added, e)
		}
	}
	for k, e := range beforeSet {
		if _, ok := afterSet[k]; !ok {
			delta.Removed = append(delta.Removed, e)
		}
	}
	for k, a := range afterSet {
		if b, ok := beforeSet[k]; ok && a.Value != b.Value {
			delta.Changed = append(delta.Changed, a)
		}
	}
	sortElems(delta.Added)
	sortElems(delta.Removed)
	sortElems(delta.Changed)
	return delta
}

func sortElems(es []contracts.Element) {
	sort.Slice(es, func(i, j int) bool {
		if es[i].Role != es[j].Role {
			return es[i].Role < es[j].Role
		}
		return es[i].Name < es[j].Name
	})
}

// GetPinchtabRef returns the PinchTab reference or XPath for a given handle.
func (m *ZeroDOMMapper) GetPinchtabRef(handle string) (string, bool) {
	ref, ok := m.HandleMap[handle]
	return ref, ok
}
