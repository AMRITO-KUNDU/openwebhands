// Package webhook pushes what happens to an HTTP endpoint.
//
// Polling a session for progress is what you do when nothing pushes. Every
// platform in this category wires itself into a backend with signed callbacks on
// completion and failure, and this is that: an event bus subscriber that posts
// each event to a URL.
//
// The one thing it must never do is slow the agent down. A webhook endpoint that
// is down, slow, or simply gone must not add a millisecond to a click — so events
// go onto a bounded queue and a slow consumer loses events rather than holding up
// the browser. That is a deliberate trade: a dropped notification is recoverable,
// a stalled run is not.
package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"openwebhands/contracts"
	"openwebhands/kernel"
)

// Observer implements kernel.Plugin. It subscribes to the bus and posts.
type Observer struct {
	url    string
	secret string
	client *http.Client
	queue  chan contracts.Event
	done   chan struct{}
	// dropped counts events the queue could not take. It is reported rather than
	// hidden: a silent drop is how you conclude your webhook works when it does not.
	dropped int
}

func (o *Observer) Name() string { return "observer-webhook" }

func (o *Observer) Manifest() contracts.Manifest {
	return contracts.Manifest{
		Name:     "observer-webhook",
		Version:  "0.1.0",
		Language: "go",
		Entry:    ".",
		Provides: []string{"observation"},
	}
}

// Init reads the destination. No URL means no webhook, which is not an error —
// most runs do not have one, and a plugin that refused to start would make the
// whole daemon refuse.
func (o *Observer) Init(ctx context.Context, deps kernel.Dependencies) error {
	o.url = contracts.Env("WEBHOOK")
	if o.url == "" {
		return nil
	}
	o.secret = contracts.Env("WEBHOOK_SECRET")
	o.client = &http.Client{Timeout: 10 * time.Second}
	o.queue = make(chan contracts.Event, 256)
	o.done = make(chan struct{})

	if deps.Bus == nil {
		return fmt.Errorf("observer-webhook: no event bus")
	}
	for _, topic := range []string{"action.after", "navigate.after", "tool.call"} {
		t := topic
		deps.Bus.Subscribe(t, func(e contracts.Event) {
			select {
			case o.queue <- e:
			default:
				o.dropped++ // never block the browser for a notification
			}
		})
	}
	return nil
}

func (o *Observer) Start(ctx context.Context) error {
	if o.url == "" {
		return nil
	}
	go func() {
		for {
			select {
			case <-o.done:
				return
			case e := <-o.queue:
				o.post(e)
			}
		}
	}()
	return nil
}

func (o *Observer) Stop(ctx context.Context) error {
	if o.done != nil {
		close(o.done)
	}
	return nil
}

// post sends one event. A failure is logged and dropped — retrying would need a
// durable queue, and pretending to retry without one is worse than admitting the
// event is gone.
func (o *Observer) post(e contracts.Event) {
	body, err := json.Marshal(map[string]any{
		"topic":     e.Topic,
		"timestamp": e.Timestamp.Format(time.RFC3339Nano),
		"source":    e.Source,
		"payload":   e.Payload,
		"dropped":   o.dropped,
	})
	if err != nil {
		return
	}
	req, err := http.NewRequest(http.MethodPost, o.url, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "openwebhands-webhook/1")
	if o.secret != "" {
		// HMAC over the exact bytes sent, so the receiver can tell a real event
		// from anything else that can reach the URL.
		mac := hmac.New(sha256.New, []byte(o.secret))
		mac.Write(body)
		req.Header.Set("X-Openwebhands-Signature", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	}
	resp, err := o.client.Do(req)
	if err != nil {
		return
	}
	_ = resp.Body.Close()
}

// Dropped reports how many events the queue refused. It exists so a caller can
// see the number rather than assume zero.
func (o *Observer) Dropped() int { return o.dropped }

// URL reports the configured destination, or empty.
func (o *Observer) URL() string { return o.url }
