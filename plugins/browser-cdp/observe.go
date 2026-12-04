package browser

import (
	"strings"
	"time"

	"github.com/go-rod/rod/lib/proto"
	"openwebhands/contracts"
)

// What the page did: console lines, network requests and dialogs.
//
// These are the signals an agent needs when an action "worked" but the page
// disagreed — a 500 behind a friendly toast, or a confirm() nobody answered.

// Console returns the console messages captured so far.
func (t *CDPTab) Console() []contracts.ConsoleMessage {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]contracts.ConsoleMessage, len(t.console))
	copy(out, t.console)
	return out
}

// Network returns the network requests observed so far.
func (t *CDPTab) Network() []contracts.NetworkEvent {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]contracts.NetworkEvent, len(t.network))
	copy(out, t.network)
	return out
}

// Dialogs returns the JavaScript dialogs seen so far.
func (t *CDPTab) Dialogs() []contracts.Dialog {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]contracts.Dialog, len(t.dialogs))
	copy(out, t.dialogs)
	return out
}

// ClearEvents empties the console, network and dialog buffers.
func (t *CDPTab) ClearEvents() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.console = nil
	t.network = nil
	t.dialogs = nil
}

// startWatchers subscribes to console, network and dialog events, so the
// framework records what the page does — and so a blocking dialog is
// auto-dismissed rather than hanging the run.
func (t *CDPTab) startWatchers() {
	page := t.Page
	_ = proto.RuntimeEnable{}.Call(page)
	_ = proto.NetworkEnable{}.Call(page)
	_ = proto.PageEnable{}.Call(page)

	// EachEvent runs the event loop and blocks until the page closes, so it must
	// run in its own goroutine. Calling it inline here deadlocks Ensure — which
	// holds the browser lock — and every browser operation then hangs until the
	// 30s timeout. This was found by the first live run, not by the compiler.
	go page.EachEvent(
		func(e *proto.RuntimeConsoleAPICalled) {
			parts := make([]string, 0, len(e.Args))
			for _, a := range e.Args {
				parts = append(parts, remoteObjectText(a))
			}
			t.recordConsole(string(e.Type), strings.Join(parts, " "))
		},
		func(e *proto.NetworkRequestWillBeSent) {
			if e.Request != nil {
				t.recordNetwork(e.Request.Method, e.Request.URL)
			}
		},
		func(e *proto.PageJavascriptDialogOpening) {
			t.recordDialog(string(e.Type), e.Message)
			// Auto-dismiss: a dialog with no handler stalls page execution.
			_ = proto.PageHandleJavaScriptDialog{Accept: false, PromptText: ""}.Call(page)
		},
	)()
}

func (t *CDPTab) recordConsole(level, text string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.console = appendCappedConsole(t.console, contracts.ConsoleMessage{Level: level, Text: text, Time: time.Now()}, t.maxEvents)
}

func (t *CDPTab) recordNetwork(method, url string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.network = appendCappedNetwork(t.network, contracts.NetworkEvent{Method: method, URL: url, Time: time.Now()}, t.maxEvents)
}

func (t *CDPTab) recordDialog(typ, msg string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.dialogs = append(t.dialogs, contracts.Dialog{Type: typ, Message: msg, Handled: true, Time: time.Now()})
}

// remoteObjectText renders a console argument to text.
func remoteObjectText(o *proto.RuntimeRemoteObject) string {
	if o == nil || o.Value.Nil() {
		return ""
	}
	return o.Value.Str()
}

// appendCappedConsole appends and trims the buffer to max (0 = unbounded).
func appendCappedConsole(buf []contracts.ConsoleMessage, m contracts.ConsoleMessage, max int) []contracts.ConsoleMessage {
	buf = append(buf, m)
	if max > 0 && len(buf) > max {
		buf = buf[len(buf)-max:]
	}
	return buf
}

// appendCappedNetwork appends and trims the buffer to max (0 = unbounded).
func appendCappedNetwork(buf []contracts.NetworkEvent, e contracts.NetworkEvent, max int) []contracts.NetworkEvent {
	buf = append(buf, e)
	if max > 0 && len(buf) > max {
		buf = buf[len(buf)-max:]
	}
	return buf
}
