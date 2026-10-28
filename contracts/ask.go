package contracts

import (
	"sync"
	"time"
)

// An Ask is something the agent needs from a person before it can carry on: a
// code to scan, a one-time code, a captcha, an approval. It carries a live
// picture of the part of the page that needs attention, so the person can see
// what they are being asked about instead of being told about it.
type Ask struct {
	ID      string    `json:"id"`
	Kind    string    `json:"kind"`   // qr, code, captcha, approval or other
	Detail  string    `json:"detail"` // what the page says it wants
	Field   string    `json:"field"`  // where an answer goes, when it goes into a field
	AskedAt time.Time `json:"asked_at"`
	// Owner scopes the ask to the authenticated tenant. It is not exposed in
	// responses; callers supply their own identity when reading or answering.
	Owner string `json:"-"`
	// Image is a live crop of the area that needs attention, PNG. It is not
	// serialised into the ask itself — it is served as its own picture.
	Image []byte `json:"-"`
}

// A single process can serve several tenants. Keep each tenant's current ask
// separate so a live-view client cannot read or answer another tenant's prompt.
var (
	askMu    sync.Mutex
	pending  = map[string]*Ask{}
	answered = map[string]string{}
)

// PostAsk records what the agent is waiting for, replacing that owner's ask.
func PostAsk(a Ask) {
	askMu.Lock()
	defer askMu.Unlock()
	if a.AskedAt.IsZero() {
		a.AskedAt = time.Now()
	}
	if old := pending[a.Owner]; old != nil {
		delete(answered, old.ID)
	}
	pending[a.Owner] = &a
}

// PendingAsk returns the local (unowned) ask, if there is one.
func PendingAsk() (Ask, bool) { return PendingAskFor("") }

// PendingAskFor returns only the ask belonging to owner.
func PendingAskFor(owner string) (Ask, bool) {
	askMu.Lock()
	defer askMu.Unlock()
	a := pending[owner]
	if a == nil {
		return Ask{}, false
	}
	return *a, true
}

// ClearAsk forgets the local (unowned) ask.
func ClearAsk() { ClearAskFor("") }

// ClearAskFor forgets an owner's ask and any answer queued for it.
func ClearAskFor(owner string) {
	askMu.Lock()
	defer askMu.Unlock()
	if a := pending[owner]; a != nil {
		delete(answered, a.ID)
		delete(pending, owner)
	}
}

// Answer records a reply to the local (unowned) ask.
func Answer(id, value string) { _ = AnswerFor("", id, value) }

// AnswerFor accepts a reply only when id is the current ask owned by owner.
func AnswerFor(owner, id, value string) bool {
	askMu.Lock()
	defer askMu.Unlock()
	a := pending[owner]
	if a == nil || a.ID != id || value == "" {
		return false
	}
	answered[id] = value
	return true
}

// TakeAnswer returns and consumes a local answer, if one has arrived.
func TakeAnswer(id string) (string, bool) { return TakeAnswerFor("", id) }

// TakeAnswerFor returns and consumes an answer for the named owner's ask.
func TakeAnswerFor(owner, id string) (string, bool) {
	askMu.Lock()
	defer askMu.Unlock()
	a := pending[owner]
	if a == nil || a.ID != id {
		return "", false
	}
	v, ok := answered[id]
	if ok {
		delete(answered, id)
	}
	return v, ok
}
