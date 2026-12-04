package extension

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// fakeExtension connects to the relay and answers calls with a fixed result, so
// the transport can be tested without a browser.
func fakeExtension(t *testing.T, url, token string, version int, answer string) *websocket.Conn {
	t.Helper()
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial relay: %v", err)
	}
	if err := conn.WriteJSON(map[string]any{
		"type": "hello", "token": token, "version": version, "browser": "test",
	}); err != nil {
		t.Fatalf("send hello: %v", err)
	}
	go func() {
		for {
			var msg call
			if err := conn.ReadJSON(&msg); err != nil {
				return
			}
			_ = conn.WriteJSON(map[string]any{
				"type": "result", "id": msg.ID, "ok": true,
				"result": json.RawMessage(answer),
			})
		}
	}()
	return conn
}

func TestRelayRejectsWrongToken(t *testing.T) {
	r := NewRelay("127.0.0.1:0", "the-right-token")
	if err := r.Start(); err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	conn, _, err := websocket.DefaultDialer.Dial(r.URL(), nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	_ = conn.WriteJSON(map[string]any{"type": "hello", "token": "wrong", "version": ProtocolVersion})

	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	var msg map[string]any
	_ = conn.ReadJSON(&msg)
	if msg["type"] != "denied" {
		t.Fatalf("reply = %v, want a denied handshake", msg)
	}
	if r.Connected() {
		t.Fatal("a wrong token left the relay connected")
	}
}

func TestRelayRejectsVersionSkew(t *testing.T) {
	r := NewRelay("127.0.0.1:0", "tok")
	if err := r.Start(); err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	conn := fakeExtension(t, r.URL(), "tok", ProtocolVersion+1, "{}")
	defer conn.Close()

	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	var msg map[string]any
	_ = conn.ReadJSON(&msg)
	if msg["type"] != "denied" {
		t.Fatalf("reply = %v, want a denied handshake on version skew", msg)
	}
}

func TestRelayRoundTrip(t *testing.T) {
	r := NewRelay("127.0.0.1:0", "tok")
	if err := r.Start(); err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	conn := fakeExtension(t, r.URL(), "tok", ProtocolVersion, `{"value":"ok"}`)
	defer conn.Close()

	deadline := time.Now().Add(2 * time.Second)
	for !r.Connected() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	raw, err := r.Do(ctx, call{Op: "ping"})
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	var got struct {
		Value string `json:"value"`
	}
	if err := json.Unmarshal(raw, &got); err != nil || got.Value != "ok" {
		t.Fatalf("result = %s (%v), want {\"value\":\"ok\"}", raw, err)
	}
}

func TestDoWithoutExtensionFailsFast(t *testing.T) {
	r := NewRelay("127.0.0.1:0", "tok")
	if err := r.Start(); err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	start := time.Now()
	_, err := r.Do(ctx, call{Op: "ping"})
	if err != ErrNoExtension {
		t.Fatalf("err = %v, want ErrNoExtension", err)
	}
	// The point of the fast path: a missing extension is an error, not a hang.
	if elapsed := time.Since(start); elapsed > 200*time.Millisecond {
		t.Fatalf("took %s to fail: a missing extension must not wait for the timeout", elapsed)
	}
}
