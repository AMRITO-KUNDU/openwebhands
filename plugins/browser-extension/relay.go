// Package extension drives the browser the user already has open, through a
// Chromium extension instead of a launched process.
//
// The driver is a transport: it speaks the same CDP commands browser-cdp sends,
// but they leave this process over a loopback WebSocket to an extension that runs
// them with chrome.debugger. Nothing above contracts.Browser knows the difference.
//
// Why this exists: the alternative is asking a person to relaunch Chrome with
// --remote-debugging-port, which loses the session that made "use my real browser"
// worth doing in the first place.
package extension

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

// ErrNoExtension means no browser extension has connected yet. It is a distinct
// error because the fix is different from a broken page: the person has to load
// the extension, not retry.
var ErrNoExtension = errors.New("no browser extension is connected: load the openwebhands extension and pair it")

// ProtocolVersion is the wire contract between this binary and the extension.
// Both sides send it in the handshake; a mismatch is reported rather than
// half-worked around, because a driver that silently accepts an old extension is
// how "it works on my machine" starts.
const ProtocolVersion = 1

// call is one request to the extension. Tab is zero for browser-level calls.
type call struct {
	Type   string          `json:"type"`
	ID     uint64          `json:"id"`
	Op     string          `json:"op"`
	Tab    int             `json:"tab,omitempty"`
	Method string          `json:"method,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
	Args   json.RawMessage `json:"args,omitempty"`
}

// reply is what the extension sends back for a call, or a spontaneous event.
type reply struct {
	Type    string          `json:"type"`
	ID      uint64          `json:"id"`
	OK      bool            `json:"ok"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   string          `json:"error,omitempty"`
	Event   string          `json:"event,omitempty"`
	Tab     int             `json:"tab,omitempty"`
	State   string          `json:"state,omitempty"`
	Message string          `json:"message,omitempty"`
}

type pending struct {
	ch chan reply
}

// Relay is the loopback server the extension dials into.
//
// It is deliberately a WebSocket on 127.0.0.1 and not a unix socket: an extension
// cannot open a unix socket, and the loopback interface is the narrowest thing
// both sides can reach. The token in the handshake is what keeps another local
// program from driving the browser.
type Relay struct {
	Token string

	mu       sync.Mutex
	conn     *websocket.Conn
	writeMu  sync.Mutex
	nextID   atomic.Uint64
	waiting  map[uint64]*pending
	onEvent  func(reply)
	addr     string
	server   *http.Server
	listener net.Listener
	done     chan struct{}
	once     sync.Once
}

// NewRelay creates a relay that will listen on addr ("" picks 127.0.0.1:0).
func NewRelay(addr, token string) *Relay {
	if addr == "" {
		addr = "127.0.0.1:0"
	}
	return &Relay{
		Token:   token,
		addr:    addr,
		waiting: map[uint64]*pending{},
		done:    make(chan struct{}),
	}
}

// Start listens and blocks in a goroutine until Close.
func (r *Relay) Start() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/extension", r.handle)
	ln, err := net.Listen("tcp", r.addr)
	if err != nil {
		return fmt.Errorf("relay listen on %s: %w", r.addr, err)
	}
	r.listener = ln
	r.addr = ln.Addr().String()
	r.server = &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := r.server.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("extension relay stopped: %v", err)
		}
	}()
	return nil
}

// Addr is the address the extension should dial, once Start has run.
func (r *Relay) Addr() string { return r.addr }

// URL is the full WebSocket URL for the extension's options page.
func (r *Relay) URL() string { return "ws://" + r.addr + "/extension" }

// OnEvent registers a handler for events the extension pushes unprompted, such as
// a handoff that a person has finished.
func (r *Relay) OnEvent(f func(reply)) {
	r.mu.Lock()
	r.onEvent = f
	r.mu.Unlock()
}

// Connected reports whether an extension is attached right now.
func (r *Relay) Connected() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.conn != nil
}

func (r *Relay) handle(w http.ResponseWriter, req *http.Request) {
	// Only loopback callers, and only the extension origin. A page cannot open a
	// WebSocket to a loopback port without the browser telling us where it came
	// from, which is why Origin is checked rather than ignored.
	if host, _, err := net.SplitHostPort(req.RemoteAddr); err != nil || !isLoopback(host) {
		http.Error(w, "loopback only", http.StatusForbidden)
		return
	}
	up := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return originAllowed(r.Header.Get("Origin")) },
	}
	conn, err := up.Upgrade(w, req, nil)
	if err != nil {
		return
	}

	// Handshake: the extension sends hello with the token it was given. It is
	// decoded as itself, not as a reply — the first version of this read it into
	// the reply type and silently dropped the token, which is exactly the kind of
	// bug a test with a fake extension exists to catch.
	conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	var hs struct {
		Type    string `json:"type"`
		Token   string `json:"token"`
		Version int    `json:"version"`
		Browser string `json:"browser"`
	}
	if err := conn.ReadJSON(&hs); err != nil {
		_ = conn.Close()
		return
	}
	conn.SetReadDeadline(time.Time{})
	if hs.Type != "hello" || subtle.ConstantTimeCompare([]byte(hs.Token), []byte(r.Token)) != 1 {
		_ = conn.WriteJSON(map[string]any{"type": "denied", "reason": "bad token"})
		_ = conn.Close()
		return
	}
	if hs.Version != ProtocolVersion {
		_ = conn.WriteJSON(map[string]any{
			"type": "denied",
			"reason": fmt.Sprintf("protocol %d, this build speaks %d: reload the extension",
				hs.Version, ProtocolVersion),
		})
		_ = conn.Close()
		return
	}

	r.mu.Lock()
	if r.conn != nil { // a reloaded extension replaces the old socket
		_ = r.conn.Close()
	}
	r.conn = conn
	r.mu.Unlock()

	_ = conn.WriteJSON(map[string]any{"type": "welcome", "version": ProtocolVersion})
	go r.readLoop(conn)
}

func (r *Relay) readLoop(conn *websocket.Conn) {
	defer func() {
		r.mu.Lock()
		if r.conn == conn {
			r.conn = nil
			for id, p := range r.waiting {
				delete(r.waiting, id)
				p.ch <- reply{Error: "the extension disconnected"}
			}
		}
		r.mu.Unlock()
		_ = conn.Close()
	}()
	for {
		var msg reply
		if err := conn.ReadJSON(&msg); err != nil {
			return
		}
		switch msg.Type {
		case "result":
			r.mu.Lock()
			p := r.waiting[msg.ID]
			delete(r.waiting, msg.ID)
			r.mu.Unlock()
			if p != nil {
				select {
				case p.ch <- msg:
				default:
				}
			}
		case "event":
			r.mu.Lock()
			h := r.onEvent
			r.mu.Unlock()
			if h != nil {
				h(msg)
			}
		}
	}
}

// Do sends one call and waits for its reply. A call with no extension connected
// fails immediately with ErrNoExtension rather than blocking until the timeout:
// waiting would turn a missing extension into a hang, which is the failure mode
// this whole change exists to remove.
func (r *Relay) Do(ctx context.Context, c call) (json.RawMessage, error) {
	if !r.Connected() {
		return nil, ErrNoExtension
	}
	c.Type = "call"
	c.ID = r.nextID.Add(1)
	p := &pending{ch: make(chan reply, 1)}

	r.mu.Lock()
	conn := r.conn
	if conn == nil {
		r.mu.Unlock()
		return nil, ErrNoExtension
	}
	r.waiting[c.ID] = p
	r.mu.Unlock()

	r.writeMu.Lock()
	err := conn.WriteJSON(c)
	r.writeMu.Unlock()
	if err != nil {
		r.mu.Lock()
		delete(r.waiting, c.ID)
		r.mu.Unlock()
		return nil, fmt.Errorf("send to extension: %w", err)
	}

	select {
	case msg := <-p.ch:
		if msg.Error != "" {
			return nil, errors.New(msg.Error)
		}
		return msg.Result, nil
	case <-ctx.Done():
		r.mu.Lock()
		delete(r.waiting, c.ID)
		r.mu.Unlock()
		return nil, ctx.Err()
	}
}

// Close stops the relay and drops the extension connection.
func (r *Relay) Close() error {
	var err error
	r.once.Do(func() {
		close(r.done)
		r.mu.Lock()
		if r.conn != nil {
			_ = r.conn.Close()
			r.conn = nil
		}
		r.mu.Unlock()
		if r.server != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			err = r.server.Shutdown(ctx)
		}
	})
	return err
}

func isLoopback(host string) bool {
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// originAllowed accepts chrome-extension:// origins and no Origin header at all
// (a native client), and nothing else.
func originAllowed(origin string) bool {
	if origin == "" {
		return true
	}
	return len(origin) > len("chrome-extension://") && origin[:len("chrome-extension://")] == "chrome-extension://"
}

// TokenFile is where the pairing token lives. It is created 0600 in the user's
// config dir, because anything that can read it can drive the browser.
func TokenFile() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, "openwebhands")
	if err := os.MkdirAll(path, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(path, "extension-token"), nil
}

// LoadOrCreateToken reads the pairing token, creating it on first run.
func LoadOrCreateToken() (string, error) {
	path, err := TokenFile()
	if err != nil {
		return "", err
	}
	if b, err := os.ReadFile(path); err == nil && len(b) >= 32 {
		return string(b), nil
	}
	tok := make([]byte, 32)
	if _, err := rand.Read(tok); err != nil {
		return "", err
	}
	hexed := make([]byte, 64)
	const digits = "0123456789abcdef"
	for i, b := range tok {
		hexed[i*2] = digits[b>>4]
		hexed[i*2+1] = digits[b&0x0f]
	}
	if err := os.WriteFile(path, hexed, 0o600); err != nil {
		return "", err
	}
	return string(hexed), nil
}
