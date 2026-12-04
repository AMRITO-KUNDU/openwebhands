package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/launcher/flags"
	"github.com/go-rod/rod/lib/proto"
	"openwebhands/contracts"
)

var tabCounter int64

// popupAttachContext exposes the operation context as a value for CDP calls,
// while its cancellation tree remains rooted in the long-lived browser context.
// Rod uses the same Browser context both for an attach request and for the Page
// it constructs, so passing a deadline context directly would poison that Page.
func (c *popupAttachContext) Value(key any) any {
	if _, ok := key.(popupAttachContextKey); ok {
		c.mu.RLock()
		defer c.mu.RUnlock()
		return c.request
	}
	return c.Context.Value(key)
}

func (c *requestContextCDPClient) Call(ctx context.Context, sessionID, method string, params interface{}) ([]byte, error) {
	if request, ok := ctx.Value(popupAttachContextKey{}).(context.Context); ok && request != nil {
		ctx = request
	}
	return c.CDPClient.Call(ctx, sessionID, method, params)
}

// findBrowser returns the first installed browser, or "" to let rod fetch one.

func (b *CDPBrowser) connect(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.client != nil {
		return nil
	}
	if b.mode == "launch" {
		leakless := os.Getenv("ROD_LEAKLESS") == "true"
		l := launcher.New().Leakless(leakless).Headless(b.headless)
		if !b.headless {
			l = l.Delete(flags.Flag("no-startup-window"))
		}

		// Use a browser that is already installed, and only fetch one when there
		// is none. Downloading ~150 MB to replace a browser the machine already
		// has is slow, and on a small machine it can exhaust memory before it
		// finishes — the fetch buffers the archive in RAM.
		// A configured binary wins over the search. ExecPath was a contract field
		// that nothing read, so setting it did nothing at all.
		if b.execPath != "" {
			l = l.Bin(b.execPath)
		} else if bin := findBrowser(); bin != "" {
			l = l.Bin(bin)
		}

		if b.proxy != "" {
			l = l.Proxy(b.proxy)
		}
		// A real profile, not a fresh one. This is the difference between an agent
		// that meets a sign-in wall on every run and one that starts already signed
		// in as the person it is working for.
		if b.profile != "" {
			l = l.UserDataDir(b.profile)
		}
		if len(b.extensions) > 0 {
			// Chrome loads only the extensions it is told about, so both flags are
			// needed: one names what to load, the other stops everything else.
			list := strings.Join(b.extensions, ",")
			l = l.Set(flags.Flag("load-extension"), list)
			l = l.Set(flags.Flag("disable-extensions-except"), list)
		}
		for _, a := range b.extraArgs {
			name := strings.TrimLeft(a, "-")
			if i := strings.Index(name, "="); i >= 0 {
				l = l.Set(flags.Flag(name[:i]), name[i+1:])
			} else {
				l = l.Set(flags.Flag(name))
			}
		}
		b.launcher = l
		url, err := l.Launch()
		if err != nil {
			return fmt.Errorf("launching browser: %w", err)
		}
		client, err := connectRodBrowser(ctx, url)
		if err != nil {
			return fmt.Errorf("connecting to launched browser: %w", err)
		}
		b.client = client
		return nil
	}

	hostPort := "127.0.0.1:9222"
	if h, ok := cdpHostPort(b.cdpURL); ok {
		hostPort = h
	}
	conn, err := net.DialTimeout("tcp", hostPort, 3*time.Second)
	if err != nil {
		return fmt.Errorf("no browser is listening at %s — start Chrome or Brave with --remote-debugging-port=%s: %w",
			hostPort, strings.TrimPrefix(hostPort, "127.0.0.1:"), err)
	}
	conn.Close()

	// A fixed CDP URL cannot name the browser's WebSocket endpoint, because its
	// path carries a UUID regenerated on every launch. So the shape everyone
	// writes down — "ws://host:port", which is exactly what this project's own
	// config.yaml and Dockerfile document — has to be resolved by asking the
	// browser for its endpoint. Without this, the documented value cannot connect.
	control := resolveControlURL(b.cdpURL)

	client, err := connectRodBrowser(ctx, control)
	if err != nil {
		return fmt.Errorf("failed to connect to CDP server at %s: %w", control, err)
	}
	b.client = client
	return nil
}

// LatePopupPending reports whether the bounded watcher is still checking for a
// window opened asynchronously by the last click.

func (t *CDPTab) ID() string { return t.id }

// digitGlyphs is a 3x5 bitmap font, enough for the numeric handles this draws.
// A font package would add weight to a binary whose whole point is that it is one
// small file, and nothing here needs more than ten digits.
var digitGlyphs = map[rune][5]uint8{
	'0': {0b111, 0b101, 0b101, 0b101, 0b111},
	'1': {0b010, 0b110, 0b010, 0b010, 0b111},
	'2': {0b111, 0b001, 0b111, 0b100, 0b111},
	'3': {0b111, 0b001, 0b111, 0b001, 0b111},
	'4': {0b101, 0b101, 0b111, 0b001, 0b001},
	'5': {0b111, 0b100, 0b111, 0b001, 0b111},
	'6': {0b111, 0b100, 0b111, 0b101, 0b111},
	'7': {0b111, 0b001, 0b001, 0b001, 0b001},
	'8': {0b111, 0b101, 0b111, 0b101, 0b111},
	'9': {0b111, 0b101, 0b111, 0b001, 0b111},
	'-': {0b000, 0b000, 0b111, 0b000, 0b000},
	'?': {0b111, 0b001, 0b011, 0b000, 0b010},
}

// webmcpProbe finds the tool list, whichever shape the page implements.
//
// The API is still moving, so this asks for every name it has been given rather
// than assuming one. A page that exposes nothing returns an empty list, which is
// the honest answer — not an error.
const webmcpProbe = `(async () => {
  const mc = navigator.modelContext;
  if (!mc) return JSON.stringify({found: false, reason: "no navigator.modelContext"});
  let tools = null;
  try {
    if (typeof mc.getTools === "function") tools = await mc.getTools();
    else if (typeof mc.listTools === "function") tools = await mc.listTools();
    else if (Array.isArray(mc.tools)) tools = mc.tools;
  } catch (e) { return JSON.stringify({found: false, reason: String(e)}); }
  if (!tools) return JSON.stringify({found: false, reason: "modelContext exposes no tool list"});
  const arr = Array.isArray(tools) ? tools : (tools.tools || []);
  return JSON.stringify({found: true, tools: arr.map(t => ({
    name: t.name || "",
    description: t.description || "",
    inputSchema: t.inputSchema || t.input_schema || t.parameters || null
  }))});
})()`

// WebMCPTools lists the tools the page exposes to agents.
func (t *CDPTab) WebMCPTools(ctx context.Context) ([]contracts.WebMCPTool, error) {
	if err := t.Ensure(ctx); err != nil {
		return nil, err
	}
	raw, err := t.Eval(ctx, webmcpProbe)
	if err != nil {
		return nil, err
	}
	var probe struct {
		Found  bool   `json:"found"`
		Reason string `json:"reason"`
		Tools  []struct {
			Name        string          `json:"name"`
			Description string          `json:"description"`
			Schema      json.RawMessage `json:"inputSchema"`
		} `json:"tools"`
	}
	if err := json.Unmarshal([]byte(raw), &probe); err != nil {
		return nil, fmt.Errorf("reading the page's tool list: %w", err)
	}
	if !probe.Found {
		return nil, nil
	}
	out := make([]contracts.WebMCPTool, 0, len(probe.Tools))
	for _, tl := range probe.Tools {
		if tl.Name == "" {
			continue
		}
		out = append(out, contracts.WebMCPTool{Name: tl.Name, Description: tl.Description, Schema: string(tl.Schema)})
	}
	return out, nil
}

// WebMCPCall invokes one of the page's own tools.
func (t *CDPTab) WebMCPCall(ctx context.Context, name string, args map[string]any) (string, error) {
	if err := t.Ensure(ctx); err != nil {
		return "", err
	}
	if name == "" {
		return "", fmt.Errorf("a tool name is required")
	}
	payload, err := json.Marshal(args)
	if err != nil {
		return "", fmt.Errorf("arguments are not JSON: %w", err)
	}
	// The name and the arguments are embedded as JSON, so a quote or a newline in
	// either cannot break out of the script.
	script := fmt.Sprintf(`(async () => {
  const mc = navigator.modelContext;
  if (!mc) return "no navigator.modelContext on this page";
  const name = %s;
  const args = %s;
  try {
    let r;
    if (typeof mc.callTool === "function") r = await mc.callTool({name: name, arguments: args});
    else if (typeof mc.executeTool === "function") r = await mc.executeTool(name, args);
    else if (typeof mc.invokeTool === "function") r = await mc.invokeTool({name: name, arguments: args});
    else return "the page's modelContext cannot be called: no callTool, executeTool or invokeTool";
    return typeof r === "string" ? r : JSON.stringify(r);
  } catch (e) { return "the tool failed: " + String(e); }
})()`, jsonLiteral(name), string(payload))
	return t.Eval(ctx, script)
}

// BlockURLs blocks requests whose URL matches any of the given patterns.
func (t *CDPTab) BlockURLs(ctx context.Context, patterns []string) error {
	if err := t.Ensure(ctx); err != nil {
		return err
	}
	return proto.NetworkSetBlockedURLs{Urls: patterns}.Call(t.Page)
}

// appendCappedNetwork appends and trims the buffer to max (0 = unbounded).

const (
	// defaultActionTimeout bounds every element/page wait. Eight seconds is
	// already generous for a control that exists: the polling ladder below ticks
	// in tens of milliseconds, so a real control settles in well under a second.
	// The old 30 s bought nothing but silence, and a caller that got it back could
	// not tell a slow page from a hang.
	defaultActionTimeout = 8 * time.Second
	// Keep the synchronous popup check short. A bounded background tail catches
	// slower window.open calls without making an ordinary click wait for them.
	popupDiscoveryTimeout  = 250 * time.Millisecond
	latePopupWatchTimeout  = 1250 * time.Millisecond
	latePopupAdoptionGrace = 250 * time.Millisecond
	// How long a navigation may wait for the page to go quiet. The document is
	// usually usable in a second or two; the rest is adverts and analytics, and an
	// agent does not need them. Twelve seconds is the point past which waiting is
	// no longer about the page and is just latency.
	defaultNavTimeout = 12 * time.Second
	// actionAttempts is how many times the driver tries one action.
	//
	// One. There used to be two retry layers stacked: the driver retried, and the
	// dispatcher above it re-found the element by name and retried again. That is
	// up to four attempts at a control that is not going to work, and no way to
	// tell from a log which layer gave up. Recovery lives in the dispatcher, which
	// is the layer that knows what a stale handle means.
	actionAttempts = 1
)

// waitActionable applies the non-pointer preconditions shared by actions: the
// element must be visible, enabled, and no longer moving. Hit-testing belongs in
// ClickAt, after the click action has scrolled the element into view. Doing it
// here incorrectly rejects fills and selects, and tests a stale off-screen point.
// actionabilityError is a control that was found but could not be acted on yet.
// A retry cannot fix it — a disabled button is still disabled 150 ms later — so
// it is reported at once with the stage that failed, and the caller learns why
// instead of paying for a second full wait.

func (e *actionabilityError) Error() string {
	if e.detail == "" {
		return "the control is " + e.stage + ", so it was not acted on"
	}
	return "the control is " + e.stage + ", so it was not acted on: " + e.detail
}

// retry runs fn up to attempts times with linear backoff, returning the last
// error. It is the mechanical part of the resilience layer: a bounded policy,
// not a decision about what to do (Article XIII).
// coveredError means the element cannot be acted on because something is over
// it. Retrying will not help — the overlay is not going to move — so it stops the
// retry loop and carries the explanation.

func (e *coveredError) Error() string {
	return fmt.Sprintf("not clicked: %s covers it at the click point — dismiss it, or target that element instead", e.what)
}

// scanFrameJS runs inside one frame and returns its interactive elements (with
// shadow paths) and the CSS selectors of the iframes it contains, so the caller
// can descend into them at the CDP level.
const scanFrameJS = `() => {
	const tags = new Set(['a','button','input','select','textarea','option']);
	const roles = new Set(['button','link','textbox','checkbox','radio','combobox','menuitem','option','tab','switch','searchbox','slider','spinbutton']);
	const norm = s => (s || '').trim().replace(/\s+/g, ' ');
	const inputType = el => typeof el.type === 'string' ? el.type.toLowerCase() : '';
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
	// The enclosing landmark a person would name to tell two identical elements
	// apart ("the Submit in the Newsletter form").
	const ctxOf = el => {
		let p = el;
		while (p && p !== document.body) {
			const t = p.tagName;
			const role = p.getAttribute('role') || '';
			if (t === 'FORM' || t === 'FIELDSET' || t === 'SECTION' || t === 'NAV' ||
			    t === 'MAIN' || t === 'HEADER' || t === 'FOOTER' || t === 'DIALOG' ||
			    role === 'dialog' || role === 'region' || role === 'search') {
				const h = p.querySelector('h1,h2,h3,h4,h5,legend,caption');
				const label = norm(p.getAttribute('aria-label') || (h ? h.textContent : '') || '');
				if (label) return label;
			}
			p = p.parentElement;
		}
		return '';
	};
	// The label a person sees, which for a radio or a checkbox is the text beside
	// it — not the name="q1" attribute, which means nothing to a reader.
	const labelOf = el => {
		if (el.id) {
			const byFor = document.querySelector('label[for="' + CSS.escape(el.id) + '"]');
			if (byFor) return norm(byFor.textContent);
		}
		const wrap = el.closest('label');
		if (wrap) return norm(wrap.textContent);
		const labelledBy = el.getAttribute('aria-labelledby');
		if (labelledBy) {
			const t = labelledBy.split(/\s+/).map(id => {
				const e = document.getElementById(id);
				return e ? e.textContent : '';
			}).join(' ');
			if (norm(t)) return norm(t);
		}
		return '';
	};

	// A person perceives only what is visible, and so must this: a hidden step of a
	// wizard, or a duplicate of a widget that is not on screen, is not something
	// anyone would try to click — and including it turns one obvious target into an
	// ambiguous pair. Matches Playwright's definition of visible.
	const isVisible = el => {
		if (el.hidden) return false;
		const cs = getComputedStyle(el);
		if (cs.display === 'none' || cs.visibility === 'hidden') return false;
		const r = el.getBoundingClientRect();
		return r.width > 0 && r.height > 0;
	};
	const els = [];
	const frames = [];
const walk = (root, steps, depth) => {
// Keep the scan bounded without hiding ordinary controls at the end of a
// long article, issue list or archive page. The old limit of 80 made those
// targets impossible to find even though they were visible and accessible.
if (depth > 6 || els.length >= 2048) return;
			let nodes;
			try { nodes = root.querySelectorAll('*'); } catch (e) { return; }
					for (const el of nodes) {
						const tag = el.tagName.toLowerCase();
						if (tag === 'iframe' && root === document) { frames.push(cssPath(el)); continue; }
						const explicitRole = (el.getAttribute('role') || '').trim().split(/\s+/)[0];
						const type = inputType(el);
						const isDraggable = el.draggable || el.getAttribute('draggable') === 'true' ||
							el.classList.contains('draggable') || el.hasAttribute('data-draggable');
						let role = explicitRole || tag;
						if (!explicitRole) {
						if (isDraggable && !tags.has(tag)) role = 'draggable';
						else if (tag === 'a' && el.hasAttribute('href')) role = 'link';
						else if (tag === 'button' || tag === 'summary') role = 'button';
					else if (tag === 'textarea') role = 'textbox';
					else if (tag === 'select') role = el.multiple ? 'listbox' : 'combobox';
					else if (tag === 'option') role = 'option';
					else if (tag === 'input') {
						if (type === 'checkbox') role = 'checkbox';
						else if (type === 'radio') role = 'radio';
						else if (type === 'range') role = 'slider';
						else if (type === 'number') role = 'spinbutton';
						else if (['button','submit','reset','image'].includes(type)) role = 'button';
						else if (type === 'search') role = 'searchbox';
						else if (type !== 'hidden' && type !== 'file') role = 'textbox';
					}
				}
			// A field is often empty and unlabelled, its only clue a placeholder or a
			// name attribute. Without these an empty textarea is invisible to map and
			// find, which makes a form impossible to fill.
			const heading = tag === 'a' && (!el.getAttribute('role') || el.getAttribute('role').trim() === 'link')
				? el.querySelector('h1,h2,h3,h4,h5,h6') : null;
				const headingName = norm(heading && (heading.innerText || heading.textContent || ''));
				const fullText = norm(el.innerText || el.textContent || '');
				const conciseHeading = headingName && fullText.length > headingName.length + 32 && fullText.includes(headingName)
					? headingName : '';
				// A tooltip describes an action; it is not the action's name when a
				// person can already read the link or button label.
				const visibleActionName = (tag === 'a' || tag === 'button') ? fullText : '';
				const name = norm(el.getAttribute('aria-label') || labelOf(el) ||
					el.getAttribute('placeholder') || conciseHeading || visibleActionName ||
					el.getAttribute('title') || el.getAttribute('name') || el.value || fullText || '');
					// A visible non-semantic target can still respond to a click through a
					// pointer cursor or a delegated framework handler. Look marks those live
					// nodes before Find/Resolve runs. Exclude document-wide wrappers, and keep
					// the innermost same-name live node so a footer and its label do not become
					// two ambiguous targets; clicking the label still bubbles to its handler.
					const liveGeneric = el.getAttribute('data-owh-live') === '1' &&
						!tags.has(tag) && !roles.has(role) && !isDraggable && tag !== 'html' && tag !== 'body';
					const hasSameNameLiveDescendant = liveGeneric &&
						Array.from(el.querySelectorAll('[data-owh-live="1"]')).some(child => {
							if (!isVisible(child)) return false;
						const childName = norm(child.getAttribute('aria-label') || labelOf(child) ||
							child.getAttribute('title') || child.getAttribute('name') || child.value ||
							child.innerText || child.textContent || '');
						return childName === name;
						});
					if ((tags.has(tag) || roles.has(role) || isDraggable || liveGeneric && !hasSameNameLiveDescendant) && name && isVisible(el)) {
						els.push({ role: role, name: name, ctx: ctxOf(el), steps: steps.concat([{ t: 'e', s: cssPath(el) }]) });
					}
			if (el.shadowRoot) walk(el.shadowRoot, steps.concat([{ t: 's', s: cssPath(el) }]), depth + 1);
		}
	};
	walk(document, [], 0);
	return JSON.stringify({ els: els, frames: frames });
}`

// arrowParams matches a function's parameter list: "()", "(a, b)", "x", or "".
var arrowParams = regexp.MustCompile(`^(\(\s*[\w$,\s]*\)|[\w$]*)?$`)

// Call runs one CDP method on the page, bounded by the action timeout.
func (t *CDPTab) Call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	bctx, cancel := context.WithTimeout(ctx, defaultActionTimeout)
	defer cancel()
	return t.Page.Context(bctx).Call(bctx, string(t.Page.SessionID), method, params)
}

// keyAliases maps the names a caller is likely to write to what a key event
// needs. Only the keys that change what a page does are listed; anything else is
// a printable character and is handled by resolveKey.
var keyAliases = map[string]struct {
	code string
	vk   int
	text string
}{
	"enter": {"Enter", 13, "\r"}, "return": {"Enter", 13, "\r"},
	"escape": {"Escape", 27, ""}, "esc": {"Escape", 27, ""},
	"tab": {"Tab", 9, ""}, "space": {"Space", 32, " "},
	"backspace": {"Backspace", 8, ""}, "delete": {"Delete", 46, ""},
	"arrowup": {"ArrowUp", 38, ""}, "up": {"ArrowUp", 38, ""},
	"arrowdown": {"ArrowDown", 40, ""}, "down": {"ArrowDown", 40, ""},
	"arrowleft": {"ArrowLeft", 37, ""}, "left": {"ArrowLeft", 37, ""},
	"arrowright": {"ArrowRight", 39, ""}, "right": {"ArrowRight", 39, ""},
	"home": {"Home", 36, ""}, "end": {"End", 35, ""},
	"pageup": {"PageUp", 33, ""}, "pagedown": {"PageDown", 34, ""},
}

// Modifier bits, as CDP defines them.
const (
	modAlt   = 1
	modCtrl  = 2
	modMeta  = 4
	modShift = 8
)

// blockJS looks for the two things a flow stops for: a code to scan, and a code
// to type. Both are identified by what the page SAYS, not by a site-specific
// selector, so it works on a site nobody has written an adapter for.
const blockJS = `() => {
  const said = (e) => {
    if (!e) return '';
    return [e.getAttribute && e.getAttribute('aria-label'), e.getAttribute && e.getAttribute('alt'),
            e.getAttribute && e.getAttribute('placeholder'), e.textContent]
           .filter(Boolean).join(' ').toLowerCase();
  };
  const visible = (e) => {
    const r = e.getBoundingClientRect();
    if (r.width < 4 || r.height < 4) return false;
    const st = getComputedStyle(e);
    return st.display !== 'none' && st.visibility !== 'hidden' && parseFloat(st.opacity) > 0.05;
  };
  // A code to SCAN: a square, visible canvas or inline image, with context that
  // says what it is for.
  const scanWords = /scan|qr|whatsapp|link a device|link device|authenticator|set ?up|pair/;
  let qr = null;
  for (const e of document.querySelectorAll('canvas, img, svg')) {
    if (!visible(e)) continue;
    const r = e.getBoundingClientRect();
    if (r.width < 100 || r.height < 100) continue;
    if (Math.abs(r.width - r.height) > Math.max(10, r.width * 0.12)) continue;
    const tag = e.tagName.toLowerCase();
    const src = (e.getAttribute('src') || '');
    const looks = tag === 'canvas' || tag === 'svg' || src.startsWith('data:image');
    if (!looks) continue;
    let ctx = said(e);
    for (let n = e.parentElement, i = 0; n && i < 4; n = n.parentElement, i++) ctx += ' ' + said(n);
    if (scanWords.test(ctx)) {
      qr = { kind: 'qr', detail: said(e).trim().slice(0, 140) || 'a code to scan',
             box: [r.left, r.top, r.width, r.height] };
      break;
    }
  }
  if (qr) return JSON.stringify(qr);
  // A code to TYPE: a one-time-code field, or a short numeric box beside a word
  // that says what it is for.
  const codeWords = /verification|verify|one[- ]time|passcode|security code|code|otp|pin/;
  const inputs = [...document.querySelectorAll('input')].filter(visible);
  let field = inputs.find(i => (i.getAttribute('autocomplete') || '').toLowerCase() === 'one-time-code');
  if (!field) {
    field = inputs.find(i => {
      const numeric = (i.getAttribute('inputmode') || '') === 'numeric';
      const short = Number(i.getAttribute('maxlength') || 0) >= 4 && Number(i.getAttribute('maxlength') || 0) <= 8;
      const len = Number(i.getAttribute('maxlength') || 0);
      let ctx = said(i);
      if (i.id) { const l = document.querySelector('label[for="' + CSS.escape(i.id) + '"]'); ctx += ' ' + said(l); }
      for (let n = i.parentElement, k = 0; n && k < 3; n = n.parentElement, k++) ctx += ' ' + said(n);
      return codeWords.test(ctx) && (numeric || short || len === 0);
    });
  }
  if (field) {
    let name = field.getAttribute('aria-label') || field.getAttribute('placeholder') || field.name || '';
    if (field.id) {
      const l = document.querySelector('label[for="' + CSS.escape(field.id) + '"]');
      if (l && l.textContent.trim()) name = l.textContent.trim();
    }
    const fr = field.getBoundingClientRect();
    return JSON.stringify({ kind: 'code', detail: 'a one-time code', where: name.trim().slice(0, 80),
                            box: [fr.left, fr.top, fr.width, fr.height] });
  }
  return JSON.stringify({ kind: '', detail: '', where: '', box: null });
}`

// FindBlock reports what, if anything, is stopping the flow.
func (t *CDPTab) FindBlock(ctx context.Context) (contracts.Block, error) {
	var b contracts.Block
	res, err := t.Page.Context(ctx).Eval(blockJS)
	if err != nil {
		return b, err
	}
	if res == nil {
		return b, nil
	}
	raw := res.Value.Str()
	if raw == "" {
		// An empty answer is not "nothing is blocking" — it is the probe failing,
		// and reporting it as "nothing" would hide a mid-flow stop behind a
		// cheerful silence.
		return b, fmt.Errorf("the page probe returned nothing")
	}
	if err := json.Unmarshal([]byte(raw), &b); err != nil {
		return b, err
	}
	return b, nil
}

// changeJS counts DOM mutations. It is how a caller can tell whether an action
// changed anything without re-reading the page to find out.
//
// Re-reading the whole page after every action is the single most expensive
// thing this framework did: a click that opened a menu and a click that did
// nothing both cost a full snapshot and accessibility-tree pass, and the second
// one learned nothing. A mutation counter makes "nothing happened" cost one
// number instead of a page.
const changeJS = `(function () {
  if (window.__owh_watching) { return; }
  window.__owh_watching = true;
  window.__owh_gen = window.__owh_gen || 0;
  try {
    new MutationObserver(function () { window.__owh_gen++; })
      .observe(document, { subtree: true, childList: true, attributes: true, characterData: true });
  } catch (e) {}
})();`

// PageChanged reports whether the page has moved since the last call: its
// document URL (excluding an in-page fragment) changed, or the DOM mutated.
// A hash-only anchor move does not change the document content and should not
// trigger an expensive full-page accessibility remap. The first call always
// says yes, because nothing has been observed yet.
