package mapper

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"openwebhands/contracts"
	browser "openwebhands/plugins/browser-cdp"
)

// interactiveRoles defines which element roles/tags are considered interactive.
var interactiveRoles = map[string]bool{
	"button": true, "link": true, "textbox": true, "checkbox": true,
	"radio": true, "combobox": true, "menuitem": true, "tab": true,
	"switch": true, "slider": true, "searchbox": true, "draggable": true,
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

	// extractor, when set, turns the page's HTML into the content a person would
	// read. Optional: without it Read falls back to the page's raw text.
	extractor contracts.Extractor

	// pdfReader, when set, turns a PDF into text. Optional, and separate from the
	// extractor: a PDF is not HTML, and Chrome's viewer exposes nothing at all.
	pdfReader contracts.PDFReader

	// refMeta is what each handle stood for when it was issued: the role, the name
	// and the surrounding landmark. It is the memory that makes healing possible.
	refMeta map[string]contracts.Element

	// axSeen counts how many times each role+name has been emitted in the current
	// scan, so duplicates get distinct identifiers.
	axSeen map[string]int

	// lastLook is what the previous Look described, so the next one can report
	// only what changed. Cleared on navigation: a new page is a new page.
	lastLook map[string]contracts.Element
}

// axIdent builds a unique identifier for an accessibility node. Two buttons both
// named "Submit" are different elements and must not share a ref, or a caller
// cannot tell them apart — which is exactly how a misclick happens.
func (m *ZeroDOMMapper) axIdent(role, name string) string {
	base := "ax:" + role + "|" + name
	if m.axSeen == nil {
		m.axSeen = map[string]int{}
	}
	m.axSeen[base]++
	if n := m.axSeen[base]; n > 1 {
		return fmt.Sprintf("%s#%d", base, n)
	}
	return base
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
// remember records what each handle stands for, so a handle that dies can be
// re-found by what it was rather than by where it used to be.
func (m *ZeroDOMMapper) remember(els []contracts.Element) {
	if m.refMeta == nil {
		m.refMeta = map[string]contracts.Element{}
	}
	for _, e := range els {
		if e.Handle != "" && e.Name != "" {
			m.refMeta[e.Handle] = e
		}
	}
}

// Heal re-finds an element whose handle no longer resolves, and returns a handle
// that does. See the interface for why this exists: a stale handle is the most
// common way a real flow breaks, and it is not something the caller did wrong.
//
// It returns a *handle*, not an identifier: the actions take a handle and look
// the identifier up themselves, and handing them the wrong one of the two is a
// silent, confusing failure.
func (m *ZeroDOMMapper) Heal(ctx context.Context, tab contracts.Tab, handle string) (string, bool) {
	meta, ok := m.refMeta[handle]
	if !ok || meta.Name == "" {
		return "", false
	}
	els, err := m.Find(ctx, tab, meta.Name, "text")
	if err != nil || len(els) == 0 {
		return "", false
	}
	// A re-find is useful only when it identifies one target. Role and landmark
	// context narrow a repeated name; if it is still ambiguous, refusing is safer
	// than silently acting on whichever match happened to be scanned first.
	contextName := meta.Attrs["context"]
	var matches []contracts.Element
	for _, e := range els {
		if e.Handle == "" || e.Role != meta.Role || !sameAccessibleName(e.Name, meta.Name) {
			continue
		}
		if contextName != "" && e.Attrs["context"] != contextName {
			continue
		}
		matches = append(matches, e)
	}
	if len(matches) != 1 {
		return "", false
	}
	// The stable public ref can remain the same while its path is refreshed in
	// HandleMap. The dispatcher must still retry that locator.
	match := matches[0]
	m.remember(matches)
	return match.Handle, true
}

func sameAccessibleName(a, b string) bool {
	return strings.EqualFold(strings.Join(strings.Fields(a), " "), strings.Join(strings.Fields(b), " "))
}

// Locator returns the identifier behind a handle. Refs are allocated in scan
// order, so this is a reverse lookup rather than a second bookkeeping map — the
// number of refs on a page is small and a miss is cheap.
func (m *ZeroDOMMapper) Locator(handle string) (string, bool) {
	for ident, r := range m.refByKey {
		if r == handle {
			return ident, true
		}
	}
	return "", false
}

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
// syncPage starts a fresh ref space when the page changes, so refs are scoped to
// a page and a recipe begins at 1. Within a page, refs are kept.
// syncPage clears per-page state when the page changes, and reports whether it did.
//
// The answer matters: a look taken right after a navigation is looking at a page
// that is still arriving, and a look taken on a settled page is not. That is the
// only signal needed to know when to be patient.
func (m *ZeroDOMMapper) syncPage(url string) bool {
	if url == m.lastURL {
		return false
	}
	for k := range m.refByKey {
		delete(m.refByKey, k)
	}
	for k := range m.HandleMap {
		delete(m.HandleMap, k)
	}
	for k := range m.PinchtabRefs {
		delete(m.PinchtabRefs, k)
	}
	m.refMeta = make(map[string]contracts.Element)
	m.axSeen = map[string]int{}
	m.lastLook = nil
	m.nextRef = 0
	m.lastURL = url
	return true
}

// Find searches the page for elements matching query and returns them with
// stable refs. by is "text" (default), "regex" or "role". It is a locator
// primitive: it reports what matches and never decides which to use — that
// choice belongs to the caller (Article XIII). It sees into shadow roots and
// same-origin iframes.
// SetExtractor installs the content extractor used by Read. It is optional — the
// mapper works without one — which is what makes the extractor a swappable part
// rather than a dependency of the core.
func (m *ZeroDOMMapper) SetExtractor(e contracts.Extractor) { m.extractor = e }

// SetPDFReader installs the PDF text extractor used by Read on a PDF document.
func (m *ZeroDOMMapper) SetPDFReader(r contracts.PDFReader) { m.pdfReader = r }

// fetchURL retrieves a document, carrying the browser's cookies for it so an
// authenticated file is fetched as the session rather than as a stranger.
//
// It fetches from here rather than in the page because a PDF does not become the
// page: Chrome hands it to a viewer, leaving the tab on about:blank, where a fetch
// would be cross-origin and would fail for a reason that has nothing to do with
// the file.
func (m *ZeroDOMMapper) fetchURL(ctx context.Context, tab *browser.CDPTab, url string) ([]byte, bool) {
	if m.httpClient == nil || url == "" {
		return nil, false
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false
	}
	req.Header.Set("User-Agent", "openwebhands")
	if c := tab.CookieHeader(ctx, url); c != "" {
		req.Header.Set("Cookie", c)
	}
	resp, err := m.httpClient.Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, false
	}
	// A cap, so a mislabelled .pdf that is really a gigabyte cannot exhaust memory.
	data, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil || len(data) == 0 {
		return nil, false
	}
	return data, true
}

// isPDFURL reports whether a URL addresses a PDF document.
func isPDFURL(u string) bool {
	l := strings.ToLower(u)
	if i := strings.IndexAny(l, "?#"); i >= 0 {
		l = l[:i]
	}
	return strings.HasSuffix(l, ".pdf")
}

func (m *ZeroDOMMapper) Find(ctx context.Context, tab contracts.Tab, query, by string) ([]contracts.Element, error) {
	if by == "" {
		by = "text"
	}
	all, err := tab.DeepScan(ctx)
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
			// Case-insensitive: a caller writes "Address" for a field labelled
			// "Delivery address", and a match that turns on capitalisation fails
			// for no reason a person would recognise.
			hit = strings.Contains(strings.ToLower(d.Name), strings.ToLower(query))
		}
		if !hit {
			continue
		}
		// Key the ref on the element's own path, not its name: two buttons both
		// called "Submit" must not share a ref, or a caller cannot tell them apart.
		ident := contracts.EncodeDeep(d.Path)
		ref := m.refFor(ident)
		m.HandleMap[ref] = ident
		m.PinchtabRefs[ref] = true
		attrs := map[string]string{}
		if d.Context != "" {
			attrs["context"] = d.Context
		}
		out = append(out, contracts.Element{Handle: ref, Role: d.Role, Name: d.Name, Attrs: attrs})
	}
	m.remember(out)
	return out, nil
}

// reset clears the shared maps in place. Action plugins hold a reference to
// these maps, so they must be mutated, never reallocated.
// jsString quotes a Go string as a JavaScript string literal.
func jsString(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		return `""`
	}
	return string(b)
}

// reset clears only the per-scan state. It deliberately does NOT clear the
// handle map: refs are meant to stay valid within a page, and wiping them on
// every scan destroys the very handle a caller is about to act on — the delta
// wrapper re-maps between resolving a target and clicking it. The map is cleared
// by syncPage, when the page actually changes.
func (m *ZeroDOMMapper) reset() {
	m.axSeen = map[string]int{}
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
	cdpTab, ok := tab.(*browser.CDPTab)
	if !ok {
		return contracts.PageState{}, fmt.Errorf("tab is not a CDPTab")
	}
	if err := cdpTab.Ensure(ctx); err != nil {
		return contracts.PageState{}, err
	}
	if u, err := cdpTab.URL(ctx); err == nil {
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
			handleStr := m.refFor(el.Ref)
			m.HandleMap[handleStr] = el.Ref
			m.PinchtabRefs[handleStr] = true
			contractElements = append(contractElements, contracts.Element{
				Handle: handleStr,
				Role:   el.Role,
				Name:   name,
				Attrs:  map[string]string{"ref": el.Ref},
			})
		}
		m.remember(contractElements)
		return contracts.PageState{
			URL:      snapshot.URL,
			Title:    snapshot.Title,
			Elements: contractElements,
			Tokens:   estimateTokens(contractElements),
		}, nil
	}

	return m.mapWithRod(ctx, cdpTab)
}

// mapWithRod uses rod to extract elements as a fallback.
func (m *ZeroDOMMapper) mapWithRod(ctx context.Context, cdpTab *browser.CDPTab) (contracts.PageState, error) {
	m.reset()

	url, err := cdpTab.URL(ctx)
	if err != nil {
		return contracts.PageState{}, err
	}
	info, err := cdpTab.Page.Info()
	if err != nil {
		return contracts.PageState{}, err
	}
	title := info.Title

	elements, err := cdpTab.Page.Elements("*")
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

	// Deep pass: elements inside shadow roots and iframes (cross-origin
	// included), which a top-document query cannot reach.
	seen := make(map[string]bool, len(contractElements))
	for _, e := range contractElements {
		seen[e.Name] = true
	}
	if deep, derr := cdpTab.DeepScan(ctx); derr == nil {
		for _, d := range deep {
			// Skip only what the primary pass already listed. Do NOT skip
			// top-level elements: the primary pass is PinchTab, which is
			// frequently absent, and discarding non-nested elements then hides
			// every ordinary field on the page — a textarea a caller needs to
			// fill becomes unreachable.
			if seen[d.Name] {
				continue
			}
			seen[d.Name] = true
			ident := contracts.EncodeDeep(d.Path)
			h := m.refFor(ident)
			m.HandleMap[h] = ident
			m.PinchtabRefs[h] = true
			attrs := map[string]string{"deep": "true"}
			if d.Context != "" {
				attrs["context"] = d.Context
			}
			contractElements = append(contractElements, contracts.Element{
				Handle: h, Role: d.Role, Name: d.Name, Attrs: attrs,
			})
		}
	}

	m.remember(contractElements)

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
	cdpTab, ok := tab.(*browser.CDPTab)
	if !ok {
		return contracts.PageContent{}, fmt.Errorf("tab is not a CDPTab")
	}
	if err := cdpTab.Ensure(ctx); err != nil {
		return contracts.PageContent{}, err
	}
	// A page may expose an interactive but incomplete document immediately after
	// navigation. Wait for its bounded load event before taking the text snapshot.
	_ = cdpTab.WaitLoad(ctx, 5*time.Second)

	url, _ := cdpTab.URL(ctx)
	title := ""
	if info, err := cdpTab.Page.Info(); err == nil && info != nil {
		title = info.Title
	}

	// When navigation lands on an in-page anchor, read that section rather
	// than starting at the top of a potentially very long reference page.
	// Explicit selectors remain authoritative; offsets are applied by
	// fitContent to the section text just as they are to a full-page read.
	if opts.Selector == "" {
		if section, ok := fragmentSection(ctx, cdpTab); ok {
			return fitContent(url, title, section, opts), nil
		}
	}

	// Prefer the engine's native Markdown (CDP's LP domain) when present —
	// no external HTML-to-Markdown step, and it reflects post-JS state. Some sites
	// omit visible metadata from that projection, so supplement it with non-duplicate
	// lines from the current rendered body rather than silently losing those details.
	if opts.Selector == "" {
		if md, ok := nativeMarkdown(ctx, cdpTab); ok && strings.TrimSpace(md) != "" {
			if headings, err := cdpTab.Eval(ctx, `() => Array.from(document.querySelectorAll("h1,h2,h3,h4,h5,h6")).filter(el => el.getClientRects().length).map(el => (el.innerText || el.textContent || "").trim()).filter(Boolean).join("\n")`); err == nil {
				md = supplementVisibleHeadings(md, headings)
			}
			if body, err := cdpTab.Eval(ctx, "() => document.body ? document.body.innerText : ''"); err == nil {
				md = supplementVisibleText(md, body)
			}
			return fitContent(url, title, md, opts), nil
		}
	}

	// A PDF has no DOM. Chrome renders it in a viewer that exposes nothing to the
	// page — no text, no elements, not even a title — so a browser cannot read one
	// by looking at it, however good its perception of HTML is. Read the bytes and
	// extract the text instead of returning an empty page as though it were a read.
	// The tab's own URL is not enough: Chrome renders a PDF out-of-band and leaves
	// the tab on about:blank, so the request we made is the only record of it.
	docURL := url
	if !isPDFURL(docURL) && isPDFURL(cdpTab.LastURL()) {
		docURL = cdpTab.LastURL()
	}
	if m.pdfReader != nil && isPDFURL(docURL) {
		if data, ok := m.fetchURL(ctx, cdpTab, docURL); ok {
			if text, ok := m.pdfReader.Text(ctx, data); ok {
				return fitContent(url, title, text, opts), nil
			}
		}
	}

	// The main content, when an extractor is configured: the part a person would
	// actually read. Navigation, banners and footers are not just noise — they are
	// context the agent pays for and can mistake for the page. When the extractor
	// finds nothing (a listing, a search page, an application screen) this falls
	// through to the raw text, which is always a truthful answer.
	if m.extractor != nil && opts.Selector == "" {
		if html, herr := cdpTab.Eval(ctx, "() => document.documentElement.outerHTML"); herr == nil && strings.TrimSpace(html) != "" {
			if content, ok := m.extractor.Extract(ctx, html, url); ok {
				if headings, err := cdpTab.Eval(ctx, `() => Array.from(document.querySelectorAll("h1,h2,h3,h4,h5,h6")).filter(el => el.getClientRects().length).map(el => (el.innerText || el.textContent || "").trim()).filter(Boolean).join("\n")`); err == nil {
					content = supplementVisibleHeadings(content, headings)
				}
				// An extractor may omit visible metadata such as authors even when it
				// correctly captures the article. Preserve its main-content focus, but
				// add any meaningful rendered lines it left out.
				if body, berr := cdpTab.Eval(ctx, "() => document.body ? document.body.innerText : ''"); berr == nil {
					content = supplementVisibleText(content, body)
				}
				return fitContent(url, title, content, opts), nil
			}
		}
	}

	selector := "body"
	if opts.Selector != "" {
		selector = opts.Selector
	}
	// Extract in-page rather than through rod's Element(). rod waits for the
	// element to be visible and stable, which a very tall page (any real article)
	// fails to satisfy — read then timed out on pages whose text was plainly
	// there. A direct query does not wait and cannot fail that way.
	js := fmt.Sprintf(`() => { const e = document.querySelector(%s); return e ? (e.innerText || e.textContent || '') : ''; }`, jsString(selector))
	text, err := cdpTab.Eval(ctx, js)
	if err != nil {
		return contracts.PageContent{}, fmt.Errorf("reading %q: %w", selector, err)
	}
	if strings.TrimSpace(text) == "" && selector != "body" {
		return contracts.PageContent{}, fmt.Errorf("reading %q: no text in that element", selector)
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

// fragmentSection returns readable content around the page's current URL
// fragment. It prefers the nearest semantic section, then article, then the
// content following a targeted heading. A short or missing target is not useful
// context, so callers can fall back to the normal whole-page reader.
func fragmentSection(ctx context.Context, tab *browser.CDPTab) (string, bool) {
	js := `() => {
		if (!location.hash || location.hash === "#") return "";
		const target = document.querySelector(":target");
		if (!target) return "";
		let root = target.closest("section");
		if (!root) root = target.closest("article");
		if (root) return (root.innerText || root.textContent || "").trim();
		const heading = target.closest("h1,h2,h3,h4,h5,h6");
		if (!heading) return (target.innerText || target.textContent || "").trim();
		const level = Number(heading.tagName.slice(1));
		const parts = [heading.innerText || heading.textContent || ""];
		for (let node = heading.nextElementSibling; node; node = node.nextElementSibling) {
			if (/^H[1-6]$/.test(node.tagName) && Number(node.tagName.slice(1)) <= level) break;
			const text = node.innerText || node.textContent || "";
			if (text) parts.push(text);
		}
		return parts.join("\n").trim();
	}`
	text, err := tab.Eval(ctx, js)
	if err != nil || len(strings.TrimSpace(text)) < 80 {
		return "", false
	}
	return text, true
}

// nativeMarkdown asks the browser engine for Markdown directly (CDP).
func nativeMarkdown(ctx context.Context, tab *browser.CDPTab) (string, bool) {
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

// supplementVisibleHeadings preserves visible section titles that a Markdown or
// article extractor may omit. A body-text deduper cannot reliably infer headings
// when their words overlap with the prose already present, so keep them as a
// separate, bounded list of navigation landmarks.
func supplementVisibleHeadings(markdown, headings string) string {
	base := strings.TrimSpace(markdown)
	if base == "" || strings.TrimSpace(headings) == "" {
		return base
	}
	seen := strings.ToLower(strings.Join(strings.Fields(base), " "))
	var extras []string
	extraChars := 0
	for _, raw := range strings.Split(headings, "\n") {
		line := strings.Join(strings.Fields(raw), " ")
		lower := strings.ToLower(line)
		if line == "" || strings.Contains(seen, lower) {
			continue
		}
		if extraChars+len(line) > 8000 {
			break
		}
		extras = append(extras, line)
		extraChars += len(line)
		seen += " " + lower
	}
	if len(extras) == 0 {
		return base
	}
	return base + "\n\nVisible section headings:\n" + strings.Join(extras, "\n")
}

// supplementVisibleText preserves native Markdown formatting while adding
// meaningful rendered text that the browser's Markdown projection omitted.
// Single-word navigation labels and lines already represented in Markdown are
// ignored; the final page-read budget is still enforced by fitContent.
func supplementVisibleText(markdown, visible string) string {
	base := strings.TrimSpace(markdown)
	if base == "" || strings.TrimSpace(visible) == "" {
		return base
	}
	seen := strings.ToLower(strings.Join(strings.Fields(base), " "))
	var extras []string
	extraChars := 0
	for _, raw := range strings.Split(visible, "\n") {
		line := strings.Join(strings.Fields(raw), " ")
		if len(strings.Fields(line)) < 2 {
			continue
		}
		lower := strings.ToLower(line)
		if strings.Contains(seen, lower) || strings.Contains(lower, seen) {
			continue
		}
		newWords := 0
		for _, word := range strings.Fields(lower) {
			word = strings.Trim(word, `.,:;!?()[]{}"'“”‘’`)
			if len(word) >= 4 && !strings.Contains(seen, word) {
				newWords++
			}
		}
		if newWords < 2 {
			continue
		}
		if extraChars+len(line) > 32000 {
			break
		}
		extras = append(extras, line)
		extraChars += len(line)
		seen += " " + lower
	}
	if len(extras) == 0 {
		return base
	}
	return base + "\n\nAdditional visible page text:\n" + strings.Join(extras, "\n")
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
