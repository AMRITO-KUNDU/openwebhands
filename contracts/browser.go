package contracts

import (
	"context"
	"time"
)

// ProductName is the name this software calls itself, in one place.
//
// It is deliberately separate from the identifiers — the module path, the
// OPENWEBHANDS_* environment variables, the container image. Those are contracts
// with existing deployments, and renaming them is a breaking change that has to be
// done once, with a compatibility shim. This is only what a person reads, so a
// rebrand is a one-line edit here rather than a hundred edits across the tree.
const ProductName = "openwebhands"

// Download is a file a page produced instead of a page: a receipt, a statement,
// an export. Path is where it actually landed; Name is what the page suggested,
// which is usually the one a person would recognise.
type Download struct {
	Name  string
	Path  string
	URL   string
	Bytes int64
}

type Browser interface {
	// WaitDownload arms the download catcher, runs trigger (normally a click), and
	// returns the file the page produced. Without it, a page that answers with a
	// file rather than a page is a dead end — the common shape of a receipt, a
	// statement, or an export.
	WaitDownload(ctx context.Context, dir string, trigger func() error) (Download, error)

	Launch(ctx context.Context, cfg LaunchConfig) error
	Close(ctx context.Context) error

	// Tabs.
	NewTab(ctx context.Context) (Tab, error)
	OpenTab(ctx context.Context) (Tab, error)
	Tabs(ctx context.Context) ([]Tab, error)
	CurrentTab(ctx context.Context) (Tab, error)
	SwitchTab(ctx context.Context, id string) error
	CloseTab(ctx context.Context, id string) error

	SendCDP(ctx context.Context, tab Tab, method string, params any) (any, error)

	// Cookies back session persistence.
	GetCookies(ctx context.Context) ([]Cookie, error)
	SetCookies(ctx context.Context, cookies []Cookie) error
}

// Tab is the surface an agent drives. It covers navigation (including history),
// reading state, evaluating script, waiting for conditions, and capturing a
// screenshot — the primitives a "browser for LLMs" needs to move across multiple
// pages, not just scrape one.
// Actable is one element on a page, with only the operations an action needs.
//
// It exists so a plugin can act on a page without knowing which driver is underneath.
// Before this, every action plugin imported the browser-cdp plugin and type-asserted
// the interface back to its concrete type to reach the driver's own element — which
// made the interface a formality and the driver impossible to swap. The driver's
// element type stays inside the driver; this is what crosses the boundary.
//
// It is called Actable and not Element because contracts already has an Element:
// the data struct that describes a node in the page outline (handle, role, name,
// state). That one is what a page IS. This one is what you can DO to it, and
// naming them the same would have been the kind of collision that reads fine and
// breaks on contact.
type Actable interface {
	// ScrollIntoView brings the element into the viewport before anything else is
	// attempted, because a click on something below the fold is a click on nothing.
	ScrollIntoView(ctx context.Context) error

	// Focus gives the element keyboard focus, so a subsequent Input lands in it.
	Focus(ctx context.Context) error

	// Input types text into the element, replacing what it holds.
	Input(ctx context.Context, text string) error

	// Select chooses one or more options of a select element, matched by the given
	// strategy. Which strategy a page needs is the page's business, not the
	// driver's, which is why the caller passes it.
	Select(ctx context.Context, values []string, by SelectorType) error

	// Click activates the element. It is a plain left click, because a plugin that
	// needed a specific mouse button would be describing a gesture rather than an
	// intent, and none of them do.
	Click(ctx context.Context) error

	// Checked reports whether a checkbox or radio is currently set. It is a bool
	// rather than the driver's JSON value, so the caller does not learn that the
	// driver has a JSON value.
	Checked(ctx context.Context) (bool, error)

	// SetFiles points a file input at paths on the machine running the browser.
	SetFiles(ctx context.Context, paths []string) error

	// EvalBool runs a JavaScript expression and reports its truthiness, for the
	// cases where an element's own verb is not the one the page listens for.
	EvalBool(ctx context.Context, js string) (bool, error)

	// WaitVisible and WaitEnabled block until the element is in a state where an
	// action on it would do something, rather than firing into a disabled control.
	WaitVisible(ctx context.Context) error
	WaitEnabled(ctx context.Context) error
}

// SelectorType says how a value in a Select should be matched.
type SelectorType int

const (
	// SelectorText matches the option's visible text — what a person would pick.
	SelectorText SelectorType = iota
	// SelectorCSS matches an attribute selector, for options with no useful text.
	SelectorCSS
)

// Grounding names one element to be drawn over a page image. Identifier is any
// locator the tab can resolve — in practice the same ax:role:name:nth handle the
// text outline uses — and Label is what gets printed on the box.
type Grounding struct {
	Identifier string
	Label      string
}

// Block is something in the middle of a flow that only a person can clear.
type Block struct {
	Kind   string    `json:"kind"`   // "qr" or "code", empty when nothing blocks
	Detail string    `json:"detail"` // what the page says it wants
	Where  string    `json:"where"`  // for a code: the field's visible name
	Box    []float64 `json:"box"`    // for a qr: where the code is on screen
}

type Tab interface {
	ID() string
	Navigate(ctx context.Context, url string) error
	URL(ctx context.Context) (string, error)
	Close(ctx context.Context) error

	// History and reload.
	Back(ctx context.Context) error
	Forward(ctx context.Context) error
	Reload(ctx context.Context) error

	// Eval runs a JavaScript expression and returns its value as a string.
	Eval(ctx context.Context, js string) (string, error)

	// WaitFor blocks until the JavaScript expression `condition` evaluates to a
	// truthy value, or the timeout elapses. This is the primary resilience tool:
	// it replaces fixed sleeps with a real signal that the page is ready.
	WaitFor(ctx context.Context, condition string, timeout time.Duration) error

	// Screenshot captures the page as PNG bytes (the whole page if fullPage).
	// This is the visual fallback for pages structure cannot describe.
	Screenshot(ctx context.Context, fullPage bool) ([]byte, error)

	// FindBlock reports what, if anything, is stopping a flow and waiting on a
	// person: a code to scan, or a one-time code they received elsewhere.
	FindBlock(ctx context.Context) (Block, error)

	// CropPNG captures one rectangle of the page, in CSS pixels — how a login
	// code gets out of the browser and into a person's hands, because a QR is
	// drawn for a phone's camera and holds no readable text.
	CropPNG(ctx context.Context, x, y, w, h float64) ([]byte, error)

	// See captures the page as PNG bytes with each named element outlined and
	// labelled with its handle.
	//
	// This is the visual grounding an agent needs for what structure cannot carry:
	// canvas, maps, charts, and the spatial relationship between things. The
	// caller does the looking; this only supplies the picture with the same names
	// the text outline uses, so a vision model and the text description refer to
	// the same elements.
	See(ctx context.Context, marks []Grounding, fullPage bool) ([]byte, error)

	// PDF renders the page to PDF bytes.
	PDF(ctx context.Context, opts PDFOptions) ([]byte, error)

	// Emulate overrides device metrics, locale, geolocation, colour scheme and
	// network state. Zero values leave that override untouched.
	Emulate(ctx context.Context, e Emulation) error
	// ClickPoint clicks at an absolute viewport coordinate. It exists for the
	// human-verification widget, which lives inside a cross-origin iframe: no
	// element handle can reach into it, so the only way in is a real mouse event
	// at the widget's position.
	ClickPoint(ctx context.Context, x, y float64) error
	// WebMCPTools lists the tools the page exposes to agents through
	// navigator.modelContext, and WebMCPCall invokes one.
	WebMCPTools(ctx context.Context) ([]WebMCPTool, error)
	WebMCPCall(ctx context.Context, name string, args map[string]any) (string, error)

	// BlockURLs blocks requests whose URL matches any of the given patterns.
	// The primitive behind deterministic runs: block the tracker that changes
	// every time, and a test stops flapping.
	BlockURLs(ctx context.Context, patterns []string) error

	// DeepScan returns every interactive element in the page, including those
	// inside iframes (cross-origin included) and open shadow roots, each with a
	// path that can be re-resolved.
	DeepScan(ctx context.Context) ([]DeepElement, error)

	// ---- acting -------------------------------------------------------------
	//
	// ResolveElement turns a name into an Element. Act resolves it, waits until it
	// is actionable, and runs fn on it, retrying the whole attempt a bounded number
	// of times; ActLight skips the actionable check for the cases where it would
	// block a legitimate action. A plugin describes what to do to an element; the
	// driver decides how, and that is the whole reason these are here.

	ResolveElement(ctx context.Context, identifier string) (Actable, error)
	Act(ctx context.Context, identifier string, fn func(Actable) error) error
	ActLight(ctx context.Context, identifier string, fn func(Actable) error) error

	// ClickAt, Hover and Drag take the element itself rather than a name, because
	// the caller has already resolved it and acting on it twice by name would let
	// the page move between the resolve and the act.
	ClickAt(ctx context.Context, el Actable) error
	Hover(ctx context.Context, el Actable) error
	Drag(ctx context.Context, el Actable, dx, dy float64) error

	// WaitLoad blocks until the page has finished loading, or the timeout elapses.
	// It returns nil on timeout when the document arrived, because a page that
	// keeps loading is not a page that failed.
	WaitLoad(ctx context.Context, timeout time.Duration) error

	// Keys sends a key or chord to the page ("Enter", "Control+A").
	Keys(ctx context.Context, spec string) error

	// Scroll moves the viewport by a pixel delta.
	Scroll(ctx context.Context, dx, dy float64) error

	// Ensure blocks until the tab is ready to be acted on.
	Ensure(ctx context.Context) error

	// WaitIdle blocks until the page has stopped loading and settled.
	WaitIdle(ctx context.Context) error

	// ---- following a flow across pages --------------------------------------

	// LastURL and NoteNavigation carry the URL across a navigation that the driver
	// could not observe directly, so a caller can tell where it ended up.
	LastURL() string
	NoteNavigation(url string)

	// FollowNewPage reports a page that a click opened, given the page ids that
	// existed before it. A click that opens a tab is followed rather than lost.
	FollowNewPage(ctx context.Context, before []string) (string, bool)

	// PageIDs lists the open page ids, which is what FollowNewPage compares against.
	PageIDs(ctx context.Context) []string
}

// Emulation overrides how the page presents itself. Zero values leave the
// corresponding override untouched.
type Emulation struct {
	Width, Height       int
	DeviceScale         float64
	Mobile              bool
	UserAgent           string
	Timezone            string
	Locale              string
	Latitude, Longitude float64
	Offline             bool
	ColorScheme         string // "light" or "dark"
	// MediaFeatures are CSS media features to emulate, by name: "prefers-reduced-motion"
	// ("reduce"), "forced-colors" ("active"), "prefers-contrast" ("more"). A page that
	// checks any of these behaves differently, and an agent that cannot ask for them
	// cannot see the page the person sees.
	MediaFeatures map[string]string
	// CPUThrottle is a slowdown multiplier: 4 means a CPU four times slower. It is
	// how a fast datacentre machine is made to behave like the laptop the page was
	// built for, which is where layout and timing bugs actually appear.
	CPUThrottle float64
	// NetworkLatencyMS, DownloadKbps and UploadKbps throttle the network. Zero
	// means leave it alone.
	NetworkLatencyMS         int
	DownloadKbps, UploadKbps int
}

// PDFOptions controls PDF export.
type PDFOptions struct {
	Landscape       bool
	PrintBackground bool
}

type LaunchConfig struct {
	Headless    bool
	UserDataDir string
	ExecPath    string

	// Mode is "attach" (default — connect to an existing CDP endpoint) or
	// "launch" (start our own browser). Launch mode is required for Proxy and
	// ExtraArgs, which cannot be applied to a browser we merely attached to.
	Mode string

	// Proxy is an HTTP/SOCKS proxy URL, e.g. "http://user:pass@host:port".
	// Honoured in launch mode only.
	Proxy string

	// UserAgent overrides the browser's user agent. Applied over CDP, so it
	// works in both attach and launch mode.
	UserAgent string

	// Stealth removes the tells that mark a browser as automated, so a site that
	// gates on them lets the session through. It is not a guarantee against a
	// determined detector — it is the same head start a person's browser has.
	Stealth bool

	// ExtraArgs are extra browser flags such as "no-sandbox". Launch mode only.
	ExtraArgs []string
	// Extensions are unpacked extension directories to load. Chrome takes them as
	// two flags, and it will only load the ones named here — so they are carried
	// as a list and expanded at launch rather than left to the caller to spell.
	Extensions []string
}

// MediaFeatures collects only the CSS media features that were actually asked
// for. An empty value means "leave it alone", not "set it to empty".
func MediaFeatures(reducedMotion, forcedColors, contrast string) map[string]string {
	out := map[string]string{}
	if reducedMotion != "" {
		out["prefers-reduced-motion"] = reducedMotion
	}
	if forcedColors != "" {
		out["forced-colors"] = forcedColors
	}
	if contrast != "" {
		out["prefers-contrast"] = contrast
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// WebMCPTool is a tool a page exposes to agents through navigator.modelContext.
// It is the site's own function, not a scraped control: the page decides what it
// offers and what the arguments mean, which is why calling one is cheaper and
// more reliable than driving the UI that wraps it.
type WebMCPTool struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// Schema is the tool's JSON Schema for its arguments, verbatim, because
	// re-shaping someone else's schema is how a caller loses a field.
	Schema string `json:"inputSchema,omitempty"`
}

// RecordingSummary is what a finished recording turned out to be.
type RecordingSummary struct {
	Dir      string  `json:"dir"`
	Frames   int     `json:"frames"`
	Seconds  float64 `json:"seconds"`
	Video    string  `json:"video,omitempty"`
	VideoErr string  `json:"video_error,omitempty"`
}

// Recorder captures a session to something a person can look at afterwards. A
// live view is for watching; this is for the run that died at 2am.
type Recorder interface {
	Start(tab Tab, dir string, interval time.Duration) error
	Stop() (RecordingSummary, error)
	Recording() bool
}
