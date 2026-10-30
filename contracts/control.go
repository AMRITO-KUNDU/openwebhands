package contracts

import (
	"errors"
	"sync"
	"time"
)

// BrowserPauseTTL bounds an unattended human takeover lease. The lease is
// evaluated lazily on the next authenticated control or browser-tool request.
const BrowserPauseTTL = 15 * time.Minute

var (
	// ErrBrowserPaused means an automated browser operation was refused while a
	// human owns the tenant's workspace.
	ErrBrowserPaused = errors.New("browser session is paused for human takeover")
	// ErrBrowserActionInFlight means a pause/resume boundary would race an action.
	ErrBrowserActionInFlight = errors.New("a browser action is still in flight")
	// ErrTakeoverNotActive means the caller does not currently own a paused session.
	ErrTakeoverNotActive = errors.New("human takeover is not active for this session")
	// ErrControlOwnerRequired means a control request had no authenticated owner.
	ErrControlOwnerRequired = errors.New("an authenticated tenant is required for browser control")
)

type browserControlState struct {
	paused    bool
	active    int
	expiresAt time.Time
}

var browserControls = struct {
	sync.Mutex
	byOwner map[string]*browserControlState
}{byOwner: make(map[string]*browserControlState)}

// BeginBrowserAction grants one automated operation for owner. Owners must come
// from authenticated tenant identity, never from a caller-provided request field.
// A nil owner deliberately leaves non-tenant transports unchanged.
func BeginBrowserAction(owner string) (func(), error) {
	if owner == "" {
		return func() {}, nil
	}
	browserControls.Lock()
	state := browserControls.byOwner[owner]
	if state != nil && state.paused && !time.Now().Before(state.expiresAt) {
		if state.active > 0 {
			browserControls.Unlock()
			return nil, ErrBrowserActionInFlight
		}
		delete(browserControls.byOwner, owner)
		state = nil
	}
	if state != nil && state.paused {
		browserControls.Unlock()
		return nil, ErrBrowserPaused
	}
	if state == nil {
		state = &browserControlState{}
		browserControls.byOwner[owner] = state
	}
	state.active++
	browserControls.Unlock()

	var once sync.Once
	return func() {
		once.Do(func() {
			browserControls.Lock()
			defer browserControls.Unlock()
			state.active--
			if state.active == 0 && (!state.paused || !time.Now().Before(state.expiresAt)) {
				delete(browserControls.byOwner, owner)
			}
		})
	}, nil
}

// PauseBrowser marks an idle tenant workspace as human-owned. It fails closed
// when an automated operation is already in flight rather than racing the person.
func PauseBrowser(owner string) error {
	if owner == "" {
		return ErrControlOwnerRequired
	}
	browserControls.Lock()
	defer browserControls.Unlock()
	state := browserControls.byOwner[owner]
	if state != nil && state.active > 0 {
		return ErrBrowserActionInFlight
	}
	if state == nil {
		state = &browserControlState{}
		browserControls.byOwner[owner] = state
	}
	state.paused = true
	state.expiresAt = time.Now().Add(BrowserPauseTTL)
	return nil
}

// BeginTakeoverAction grants one serialized human action, and only while the
// authenticated owner holds the pause lease.
func BeginTakeoverAction(owner string) (func(), error) {
	if owner == "" {
		return nil, ErrControlOwnerRequired
	}
	browserControls.Lock()
	state := browserControls.byOwner[owner]
	if state != nil && state.paused && !time.Now().Before(state.expiresAt) && state.active == 0 {
		delete(browserControls.byOwner, owner)
		state = nil
	}
	if state == nil || !state.paused {
		browserControls.Unlock()
		return nil, ErrTakeoverNotActive
	}
	if state.active > 0 {
		browserControls.Unlock()
		return nil, ErrBrowserActionInFlight
	}
	state.active++
	browserControls.Unlock()

	var once sync.Once
	return func() {
		once.Do(func() {
			browserControls.Lock()
			defer browserControls.Unlock()
			state.active--
			if state.active == 0 && !time.Now().Before(state.expiresAt) {
				state.paused = false
				delete(browserControls.byOwner, owner)
			}
		})
	}, nil
}

// ResumeBrowser releases a tenant's pause lease. It refuses to resume while a
// human action is in flight, so the automation cannot race the last interaction.
func ResumeBrowser(owner string) error {
	if owner == "" {
		return ErrControlOwnerRequired
	}
	browserControls.Lock()
	defer browserControls.Unlock()
	state := browserControls.byOwner[owner]
	if state == nil || !state.paused {
		return nil
	}
	if state.active > 0 {
		return ErrBrowserActionInFlight
	}
	state.paused = false
	delete(browserControls.byOwner, owner)
	return nil
}

// BrowserPaused reports whether the owner currently has an active takeover lease.
func BrowserPaused(owner string) bool {
	if owner == "" {
		return false
	}
	browserControls.Lock()
	defer browserControls.Unlock()
	state := browserControls.byOwner[owner]
	if state != nil && state.paused && !time.Now().Before(state.expiresAt) && state.active == 0 {
		delete(browserControls.byOwner, owner)
		return false
	}
	return state != nil && state.paused
}
