package browser

import (
	"context"
	"strings"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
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
	t.errors = nil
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
			message := contracts.ConsoleMessage{Level: string(e.Type), Text: strings.Join(parts, " "), Time: time.Now()}
			t.recordConsole(message.Level, message.Text)
			t.fanOutConsole(message)
		},
		func(e *proto.RuntimeExceptionThrown) {
			text := e.ExceptionDetails.Text
			if e.ExceptionDetails.Exception != nil {
				if e.ExceptionDetails.Exception.Description != "" {
					text = e.ExceptionDetails.Exception.Description
				} else if v := remoteObjectText(e.ExceptionDetails.Exception); v != "" {
					text = v
				}
			}
			t.mu.Lock()
			t.errors = appendCappedConsole(t.errors, contracts.ConsoleMessage{Level: "error", Text: capEventText(text), Time: time.Now()}, t.maxEvents)
			t.mu.Unlock()
		},
		func(e *proto.NetworkRequestWillBeSent) {
			if e.Request != nil {
				t.recordNetwork(e.Request.Method, e.Request.URL)
			}
		},
		func(e *proto.NetworkResponseReceived) {
			t.recordResponse(page, e)
		},
		func(e *proto.NetworkLoadingFinished) {
			t.markResponseDone(string(e.RequestID))
		},
		func(e *proto.NetworkLoadingFailed) {
			t.markResponseDone(string(e.RequestID))
		},
		func(e *proto.PageJavascriptDialogOpening) {
			t.recordDialog(string(e.Type), e.Message)
			// Auto-dismiss: a dialog with no handler stalls page execution.
			if t.existingTarget == "" {
				_ = proto.PageHandleJavaScriptDialog{Accept: false, PromptText: ""}.Call(page)
			}
		},
	)()
}

func (t *CDPTab) recordConsole(level, text string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.console = appendCappedConsole(t.console, contracts.ConsoleMessage{Level: level, Text: capEventText(text), Time: time.Now()}, t.maxEvents)
}

func (t *CDPTab) recordNetwork(method, url string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.network = appendCappedNetwork(t.network, contracts.NetworkEvent{Method: method, URL: url, Time: time.Now()}, t.maxEvents)
}

// recordResponse keeps the main-document response, which is the one a caller
// means when it asks "what did the page return". Sub-resources are not kept:
// a page has hundreds and one of them is the page.
func (t *CDPTab) recordResponse(page *rod.Page, e *proto.NetworkResponseReceived) {
	if e == nil || e.Response == nil {
		return
	}
	info := responseInfo(e)
	t.fanOutResponse(info)
	if e.Type != proto.NetworkResourceTypeDocument || e.FrameID != page.FrameID {
		return
	}
	headers := make(map[string]string, len(e.Response.Headers))
	for name, value := range e.Response.Headers {
		// A header value is a string; Chrome can hand back a list for the rare
		// repeated header, so both shapes are flattened.
		if s := value.Str(); s != "" {
			headers[name] = s
			continue
		}
		headers[name] = value.Join(",")
	}
	t.browser.mu.Lock()
	defer t.browser.mu.Unlock()
	if page != t.Page {
		return
	}
	t.mu.Lock()
	t.lastResponse = &info
	t.mu.Unlock()
}

// responseInfo turns a CDP response into the contract's shape.
func responseInfo(e *proto.NetworkResponseReceived) contracts.ResponseInfo {
	headers := make(map[string]string, len(e.Response.Headers))
	for name, value := range e.Response.Headers {
		if s := value.Str(); s != "" {
			headers[name] = s
			continue
		}
		headers[name] = value.Join(",")
	}
	return contracts.ResponseInfo{
		URL:               e.Response.URL,
		Status:            e.Response.Status,
		StatusText:        e.Response.StatusText,
		Headers:           headers,
		MimeType:          e.Response.MIMEType,
		FromServiceWorker: e.Response.FromServiceWorker,
		RequestID:         string(e.RequestID),
	}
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

// SubscribeConsole delivers console messages as they happen, and returns the
// function that stops delivery.
func (t *CDPTab) SubscribeConsole(fn func(contracts.ConsoleMessage)) func() {
	if fn == nil {
		return func() {}
	}
	t.subMu.Lock()
	if t.consoleSubs == nil {
		t.consoleSubs = map[int]func(contracts.ConsoleMessage){}
	}
	t.nextSub++
	id := t.nextSub
	t.consoleSubs[id] = fn
	t.subMu.Unlock()
	return func() {
		t.subMu.Lock()
		delete(t.consoleSubs, id)
		t.subMu.Unlock()
	}
}

// SubscribeResponses delivers network responses as they arrive.
func (t *CDPTab) SubscribeResponses(fn func(contracts.ResponseInfo)) func() {
	if fn == nil {
		return func() {}
	}
	t.subMu.Lock()
	if t.responseSubs == nil {
		t.responseSubs = map[int]func(contracts.ResponseInfo){}
	}
	t.nextSub++
	id := t.nextSub
	t.responseSubs[id] = fn
	t.subMu.Unlock()
	return func() {
		t.subMu.Lock()
		delete(t.responseSubs, id)
		t.subMu.Unlock()
	}
}

func (t *CDPTab) fanOutConsole(message contracts.ConsoleMessage) {
	t.subMu.Lock()
	subs := make([]func(contracts.ConsoleMessage), 0, len(t.consoleSubs))
	for _, fn := range t.consoleSubs {
		subs = append(subs, fn)
	}
	t.subMu.Unlock()
	for _, fn := range subs {
		fn(message)
	}
}

func (t *CDPTab) fanOutResponse(info contracts.ResponseInfo) {
	t.subMu.Lock()
	subs := make([]func(contracts.ResponseInfo), 0, len(t.responseSubs))
	for _, fn := range t.responseSubs {
		subs = append(subs, fn)
	}
	t.subMu.Unlock()
	for _, fn := range subs {
		fn(info)
	}
}

// markResponseDone records that a request has finished arriving.
func (t *CDPTab) markResponseDone(requestID string) {
	if requestID == "" {
		return
	}
	t.subMu.Lock()
	if t.finishedResponses == nil {
		t.finishedResponses = map[string]bool{}
	}
	t.finishedResponses[requestID] = true
	// Keep the map from growing without bound on a long session.
	if len(t.finishedResponses) > 512 {
		for id := range t.finishedResponses {
			delete(t.finishedResponses, id)
			break
		}
	}
	t.subMu.Unlock()
}

// WaitResponseDone blocks, boundedly, until a response has finished arriving.
func (t *CDPTab) WaitResponseDone(ctx context.Context, requestID string, timeout time.Duration) error {
	if requestID == "" {
		return nil
	}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		t.subMu.Lock()
		done := t.finishedResponses[requestID]
		t.subMu.Unlock()
		if done {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(20 * time.Millisecond):
		}
	}
	return nil
}

func capEventText(v string) string {
	const max = 16 << 10
	if len(v) > max {
		return strings.ToValidUTF8(v[:max], "") + " [truncated]"
	}
	return v
}
