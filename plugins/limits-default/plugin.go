// Package limits is the default quota plugin: a per-tenant request rate and a cap
// on requests in flight, both held in memory.
//
// In memory is the honest default for one process, and it costs nothing when the
// limits are off. Behind more than one replica each replica enforces its own
// share, which is why this sits behind contracts.Limits rather than being a
// counter baked into the HTTP handler.
package limits

import (
	"fmt"
	"sync"
	"time"

	"openwebhands/contracts"
)

type tenantState struct {
	windowStart time.Time
	count       int
	live        int
}

// Limits enforces a per-tenant rate and a concurrency cap. A zero for either
// means that limit is off, so a deployment that configures nothing behaves as it
// did before.
type Limits struct {
	mu       sync.Mutex
	perMin   int
	maxLive  int
	byTenant map[string]*tenantState
}

var _ contracts.Limits = (*Limits)(nil)

// New returns limits with the given per-minute request cap and concurrency cap.
func New(perMinute, maxInFlight int) *Limits {
	return &Limits{perMin: perMinute, maxLive: maxInFlight, byTenant: map[string]*tenantState{}}
}

// Allow records a request and reports whether it may proceed.
func (l *Limits) Allow(tenant string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	st := l.byTenant[tenant]
	if st == nil {
		st = &tenantState{windowStart: now}
		l.byTenant[tenant] = st
	}
	if now.Sub(st.windowStart) >= time.Minute {
		st.windowStart, st.count = now, 0
	}

	if l.maxLive > 0 && st.live >= l.maxLive {
		return fmt.Errorf("tenant %q already has %d requests in flight (limit %d)",
			tenant, st.live, l.maxLive)
	}
	if l.perMin > 0 && st.count >= l.perMin {
		return fmt.Errorf("tenant %q has used %d requests this minute (limit %d)",
			tenant, st.count, l.perMin)
	}

	st.count++
	st.live++
	return nil
}

// Release gives back a slot. Safe to call for a tenant Allow refused.
func (l *Limits) Release(tenant string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if st := l.byTenant[tenant]; st != nil && st.live > 0 {
		st.live--
	}
}
