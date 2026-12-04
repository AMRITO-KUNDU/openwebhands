package extension

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"openwebhands/contracts"
)

// errUnsupported is returned by the few contract methods this driver does not
// implement yet. It is a typed error rather than a panic or a silent nil: a
// caller that asks for something the extension path cannot do deserves to know,
// and the tool surface hides those tools behind OPENWEBHANDS_TOOLS=all anyway.
var errUnsupported = errors.New("not supported through the browser extension yet")

// Driver implements contracts.Browser on top of a connected extension.
type Driver struct {
	relay *Relay

	mu      sync.Mutex
	tabs    map[int]*ExtTab
	current int
	lastURL string

	// ReadOnly refuses every action that changes the page, while leaving reads
	// alone. It is what makes lending a tab to an agent safe.
	ReadOnly bool

	// handedOff records tabs a person is currently operating. While a tab is
	// handed off, the driver refuses to act on it: the point of the handoff is
	// that the person has the wheel.
	handedOff map[int]bool
}

var _ contracts.Browser = (*Driver)(nil)

// New creates a driver over a relay. The relay must be started before Launch.
func New(r *Relay) *Driver {
	return &Driver{
		relay:     r,
		tabs:      map[int]*ExtTab{},
		handedOff: map[int]bool{},
	}
}

// Relay exposes the underlying relay, for the CLI's status output.
func (d *Driver) Relay() *Relay { return d.relay }

// Launch starts the relay and waits for an extension to pair with it.
//
// It waits rather than failing instantly because the common case is a person who
// just loaded the extension and is pasting the token; a two-second wait turns
// that into a working session instead of an error they have to reason about.
func (d *Driver) Launch(ctx context.Context, cfg contracts.LaunchConfig) error {
	if err := d.relay.Start(); err != nil {
		return err
	}
	d.relay.OnEvent(d.onEvent)

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if d.relay.Connected() {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
	return ErrNoExtension
}

// Close stops the relay.
func (d *Driver) Close(ctx context.Context) error { return d.relay.Close() }

// onEvent handles what the extension pushes without being asked: a person
// finishing a handoff, or a tab the person took back.
func (d *Driver) onEvent(msg reply) {
	d.mu.Lock()
	defer d.mu.Unlock()
	switch msg.Event {
	case "handoff":
		d.handedOff[msg.Tab] = msg.State == "waiting"
	case "closed":
		delete(d.tabs, msg.Tab)
	}
}

func (d *Driver) call(ctx context.Context, c call) (json.RawMessage, error) {
	return d.relay.Do(ctx, c)
}

func (d *Driver) cdp(ctx context.Context, tab int, method string, params any) (json.RawMessage, error) {
	var raw json.RawMessage
	if params != nil {
		b, err := json.Marshal(params)
		if err != nil {
			return nil, err
		}
		raw = b
	}
	return d.call(ctx, call{Op: "cdp", Tab: tab, Method: method, Params: raw})
}

// checkAct refuses to act on a handed-off or read-only tab.
func (d *Driver) checkAct(tab int, mutating bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.handedOff[tab] {
		return fmt.Errorf("tab %d is handed to the person: wait for them to finish, then continue", tab)
	}
	if mutating && d.ReadOnly {
		return fmt.Errorf("this session is read-only: %w", errUnsupported)
	}
	return nil
}

type tabInfo struct {
	ID    int    `json:"id"`
	URL   string `json:"url"`
	Title string `json:"title"`
}

// NewTab opens a tab in the person's browser and attaches to it.
func (d *Driver) NewTab(ctx context.Context) (contracts.Tab, error) {
	return d.open(ctx, "")
}

// OpenTab opens a tab and navigates it to url when one is given.
func (d *Driver) OpenTab(ctx context.Context) (contracts.Tab, error) {
	return d.open(ctx, "")
}

func (d *Driver) open(ctx context.Context, url string) (contracts.Tab, error) {
	args, _ := json.Marshal(map[string]any{"url": url, "active": false})
	raw, err := d.call(ctx, call{Op: "newTab", Args: args})
	if err != nil {
		return nil, err
	}
	var info tabInfo
	if err := json.Unmarshal(raw, &info); err != nil {
		return nil, fmt.Errorf("newTab reply: %w", err)
	}
	t := &ExtTab{drv: d, id: info.ID, url: info.URL}
	d.mu.Lock()
	d.tabs[info.ID] = t
	d.current = info.ID
	d.mu.Unlock()
	return t, nil
}

// Tabs lists the tabs the agent owns. Tabs the person opened are not ours to
// report: they may hold a bank, and an agent that can enumerate them can be
// talked into reading them.
func (d *Driver) Tabs(ctx context.Context) ([]contracts.Tab, error) {
	raw, err := d.call(ctx, call{Op: "tabs"})
	if err != nil {
		return nil, err
	}
	var infos []tabInfo
	if err := json.Unmarshal(raw, &infos); err != nil {
		return nil, fmt.Errorf("tabs reply: %w", err)
	}
	out := make([]contracts.Tab, 0, len(infos))
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, in := range infos {
		t := d.tabs[in.ID]
		if t == nil {
			t = &ExtTab{drv: d, id: in.ID, url: in.URL}
			d.tabs[in.ID] = t
		}
		out = append(out, t)
	}
	return out, nil
}

// CurrentTab is the tab the agent acted on last.
func (d *Driver) CurrentTab(ctx context.Context) (contracts.Tab, error) {
	d.mu.Lock()
	id := d.current
	t := d.tabs[id]
	d.mu.Unlock()
	if t != nil {
		return t, nil
	}
	tabs, err := d.Tabs(ctx)
	if err != nil {
		return nil, err
	}
	if len(tabs) == 0 {
		return d.NewTab(ctx)
	}
	return tabs[0], nil
}

// SwitchTab makes id current.
func (d *Driver) SwitchTab(ctx context.Context, id string) error {
	tab, ok := parseTabID(id)
	if !ok {
		return fmt.Errorf("not a tab id: %q", id)
	}
	args, _ := json.Marshal(map[string]any{"tab": tab})
	if _, err := d.call(ctx, call{Op: "activate", Args: args}); err != nil {
		return err
	}
	d.mu.Lock()
	d.current = tab
	d.mu.Unlock()
	return nil
}

// CloseTab closes one of the agent's tabs.
func (d *Driver) CloseTab(ctx context.Context, id string) error {
	tab, ok := parseTabID(id)
	if !ok {
		return fmt.Errorf("not a tab id: %q", id)
	}
	args, _ := json.Marshal(map[string]any{"tab": tab})
	if _, err := d.call(ctx, call{Op: "closeTab", Args: args}); err != nil {
		return err
	}
	d.mu.Lock()
	delete(d.tabs, tab)
	d.mu.Unlock()
	return nil
}

// SendCDP runs one raw CDP command against tab. This is the escape hatch every
// other method here is built on, and the reason the driver stays small.
func (d *Driver) SendCDP(ctx context.Context, tab contracts.Tab, method string, params any) (any, error) {
	t, ok := tab.(*ExtTab)
	if !ok {
		return nil, fmt.Errorf("SendCDP: tab is not an extension tab")
	}
	raw, err := d.cdp(ctx, t.id, method, params)
	if err != nil {
		return nil, err
	}
	var out any
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// GetCookies reads the cookies of the current tab's site.
func (d *Driver) GetCookies(ctx context.Context) ([]contracts.Cookie, error) {
	t, err := d.CurrentTab(ctx)
	if err != nil {
		return nil, err
	}
	et := t.(*ExtTab)
	raw, err := d.cdp(ctx, et.id, "Network.getCookies", map[string]any{})
	if err != nil {
		return nil, err
	}
	var resp struct {
		Cookies []contracts.Cookie `json:"cookies"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}
	return resp.Cookies, nil
}

// SetCookies restores cookies into the current tab's site.
func (d *Driver) SetCookies(ctx context.Context, cookies []contracts.Cookie) error {
	t, err := d.CurrentTab(ctx)
	if err != nil {
		return err
	}
	et := t.(*ExtTab)
	_, err = d.cdp(ctx, et.id, "Network.setCookies", map[string]any{"cookies": cookies})
	return err
}

// WaitDownload arms the download catcher, runs trigger, and returns the file.
// The extension reports downloads through chrome.downloads; until that lands the
// caller gets a clear error rather than a silent empty path.
func (d *Driver) WaitDownload(ctx context.Context, dir string, trigger func() error) (contracts.Download, error) {
	if err := trigger(); err != nil {
		return contracts.Download{}, err
	}
	return contracts.Download{}, fmt.Errorf("download capture: %w", errUnsupported)
}

func parseTabID(id string) (int, bool) {
	n := 0
	for _, r := range id {
		if r < '0' || r > '9' {
			return 0, false
		}
		n = n*10 + int(r-'0')
	}
	return n, id != ""
}

// randomToken is a helper kept here so the token code has no dependency on the
// crypto package layout elsewhere in the tree.
func randomToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x", b)
}
