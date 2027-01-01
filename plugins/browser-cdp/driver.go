package browser

import (
	"context"
	"sync"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
)

const (
	// defaultActionTimeout bounds every element/page wait. Eight seconds is
	// already generous for a control that exists: the polling ladder ticks in tens
	// of milliseconds, so a real control settles well under a second. The old 30 s
	// bought nothing but silence, and a caller that got it back could not tell a
	// slow page from a hang.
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
	// actionAttempts is how many times the driver tries one action. One: the
	// reason an action fails is the answer, not the attempt count.
	actionAttempts = 1
)

// changeJS installs a mutation observer that counts DOM changes, so a caller can
// ask "did anything move?" for the price of one small evaluation.
const changeJS = `(function () {
  if (window.__owh_watching) { return; }
  window.__owh_watching = true;
  window.__owh_gen = window.__owh_gen || 0;
  try {
    new MutationObserver(function () { window.__owh_gen++; })
      .observe(document, { subtree: true, childList: true, attributes: true, characterData: true });
  } catch (e) {}
})();`

// The driver's types, in one place.
//
// CDPBrowser is the connection; CDPTab is one tab on it. Everything else in this
// package is a method on one of the two.

type popupAttachContextKey struct{}

type requestContextCDPClient struct {
	rod.CDPClient
}

// CDPBrowser implements contracts.Browser using go-rod over CDP. The
// connection is established lazily on first use, so the process starts (and
// serves tools/list) even before a browser is reachable.
type CDPBrowser struct {
	mu       sync.Mutex
	client   *rod.Browser
	tabs     []*CDPTab
	current  *CDPTab
	cdpURL   string
	headless bool
	mode     string
	proxy    string
	// profile is a persistent browser profile directory. It is how an agent works
	// inside a session a person already established, rather than being shut out of
	// it: the cookies, the storage and the logins are already there, so most checks
	// never appear in the first place.
	profile  string
	execPath string
	// launcher is the process we started, kept so it can be stopped. rod's
	// Browser.Close is not enough: it disposes a browser CONTEXT when one exists
	// and leaves the browser running, which is why browsers outlived the daemon,
	// never flushed their profiles, and piled up.
	launcher         *launcher.Launcher
	userAgent        string
	extraArgs        []string
	extensions       []string
	agentTraceActive bool
}

// CDPTab wraps rod.Page to implement contracts.Tab. Page is populated on
// first use (see Ensure).
type CDPTab struct {
	agentMu        sync.Mutex
	agentDocument  string
	agentEpoch     uint64
	agentIDs       map[string]uint64
	Page           *rod.Page // Exported for action plugins to access
	existingTarget proto.TargetTargetID
	fallbackPage   *rod.Page
	id             string
	browser        *CDPBrowser
	isolated       bool
	contextBrowser *rod.Browser
	closed         bool

	// lastGen and lastURL remember what the page looked like at the last check,
	// so a caller can ask "did anything move?" for the price of one small
	// evaluation instead of a full re-scan of the page.
	lastGen int
	lastURL string
	genSeen bool

	// navURL is where this tab was last told to go. It is needed because some
	// documents do not become the page: Chrome renders a PDF out-of-band, leaving
	// the tab on about:blank with no URL of its own, so the only record that we
	// asked for a PDF is the request we made.
	navURL string

	// Live subscribers: what the page pushes, not what it remembers.
	subMu        sync.Mutex
	nextSub      int
	consoleSubs  map[int]func(contracts.ConsoleMessage)
	responseSubs map[int]func(contracts.ResponseInfo)
	// finishedResponses is which requests have finished arriving, so a reader can
	// wait for the body instead of reading a stream mid-flight.
	finishedResponses map[string]bool

	// lastResponse is the main-document response of the last navigation, kept so
	// a caller can read the status, headers and body the page actually returned.
	lastResponse *contracts.ResponseInfo

	// Watchdog buffers: what the page did, captured by the event layer.
	mu                                sync.Mutex
	console                           []contracts.ConsoleMessage
	errors                            []contracts.ConsoleMessage
	agentMouseX, agentMouseY          float64
	agentMouseButtons, agentModifiers int
	agentRoutes                       []nativeRoute
	agentRoutePage                    *rod.Page
	agentRouteCancel                  context.CancelFunc
	agentFrameChain                   []proto.DOMBackendNodeID
	agentFrameDocument                string
	agentProfilerActive               bool
	network                           []contracts.NetworkEvent
	dialogs                           []contracts.Dialog
	maxEvents                         int

	popupMu            sync.Mutex
	popupWatchDone     chan struct{}
	popupWatchCancel   context.CancelFunc
	popupPendingTarget proto.TargetTargetID
	popupGeneration    uint64
	popupGraceWaited   bool
}

// retry runs fn up to attempts times with linear backoff, returning the last
// error. It is the mechanical part of the resilience layer: a bounded policy,
// not a decision about what to do (Article XIII).
// coveredError means the element cannot be acted on because something is over
// it. Retrying will not help — the overlay is not going to move — so it stops the
// retry loop and carries the explanation.
type coveredError struct{ what string }
