package contracts

import (
	"sync"
	"time"
)

// An Ask is something the agent needs from a person before it can carry on: a
// code to scan, a one-time code, a captcha, an approval. It carries a live
// picture of the part of the page that needs attention, so the person can see
// what they are being asked about instead of being told about it.
//
// There is exactly one of these, and it is the same one whatever the page wants.
// A code to scan, a code to type, a challenge to solve and a decision to approve
// are all "here is the thing, tell me the answer" — so they are one mechanism
// with one box to fill, not four mechanisms with four. A person looking at a
// live view does not care which kind it is; neither should the framework.
type Ask struct {
	ID      string    `json:"id"`
	Kind    string    `json:"kind"`   // qr, code, captcha, approval or other
	Detail  string    `json:"detail"` // what the page says it wants
	Field   string    `json:"field"`  // where an answer goes, when it goes into a field
	AskedAt time.Time `json:"asked_at"`
	// Image is a live crop of the area that needs attention, PNG. It is not
	// serialised into the ask itself — it is served as its own picture, so a page
	// can show it as an image rather than carry base64 around in JSON.
	Image []byte `json:"-"`
}

// The store is process-wide because the tool that asks and the page that shows
// the question are different plugins in the same process. It holds at most one
// ask, because a person can only be looking at one thing at a time, and the
// newest question is the one that matters.
var (
	askMu    sync.Mutex
	pending  *Ask
	answered = map[string]string{}
)

// PostAsk records what the agent is waiting for, replacing any previous ask.
func PostAsk(a Ask) {
	askMu.Lock()
	defer askMu.Unlock()
	if a.AskedAt.IsZero() {
		a.AskedAt = time.Now()
	}
	pending = &a
}

// PendingAsk returns the ask currently waiting, if there is one.
func PendingAsk() (Ask, bool) {
	askMu.Lock()
	defer askMu.Unlock()
	if pending == nil {
		return Ask{}, false
	}
	return *pending, true
}

// ClearAsk forgets the current ask. It is called once the answer has been used,
// so a stale question cannot be answered twice.
func ClearAsk() {
	askMu.Lock()
	defer askMu.Unlock()
	pending = nil
}

// Answer records a person's reply to an ask.
func Answer(id, value string) {
	askMu.Lock()
	defer askMu.Unlock()
	answered[id] = value
}

// TakeAnswer returns and consumes the reply to an ask, if one has arrived.
func TakeAnswer(id string) (string, bool) {
	askMu.Lock()
	defer askMu.Unlock()
	v, ok := answered[id]
	if ok {
		delete(answered, id)
	}
	return v, ok
}
