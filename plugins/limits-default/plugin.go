// Package limits is the default quota plugin: a per-tenant request rate and a cap
// on requests in flight, both held in memory.
//
// In memory is the honest default for one process, and it costs nothing when the
// limits are off. Behind more than one replica each replica enforces its own
// share, which is why this sits behind contracts.Limits rather than being a
// counter baked into the HTTP handler.
//
// The rate is a golang.org/x/time/rate token bucket, one per tenant, and the
// in-flight cap is a buffered channel used as a semaphore. A token bucket is not
// the fixed window this used to be: a tenant may spend its whole per-minute
// allowance at once and then refill smoothly, rather than being cut off at a
// wall-clock minute boundary. That is the standard primitive's behaviour, and it
// is the reason the allowance is expressed as a rate rather than a count.
package limits

import (
	"fmt"
	"sync"

	"golang.org/x/time/rate"
	"openwebhands/contracts"
)

// tenantState is one tenant's limiter and, when a cap is set, its semaphore.
type tenantState struct {
	limiter *rate.Limiter // nil when no per-minute limit is configured
	live    chan struct{} // nil when no in-flight cap is configured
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

// state returns a tenant's limits, creating them on first use. Called with the
// mutex held.
func (l *Limits) state(tenant string) *tenantState {
	st := l.byTenant[tenant]
	if st == nil {
		st = &tenantState{}
		if l.perMin > 0 {
			// perMinute requests spread over a minute, with the whole allowance
			// available as a burst so an ordinary flurry is not throttled.
			st.limiter = rate.NewLimiter(rate.Limit(float64(l.perMin)/60.0), l.perMin)
		}
		if l.maxLive > 0 {
			st.live = make(chan struct{}, l.maxLive)
		}
		l.byTenant[tenant] = st
	}
	return st
}

// Allow records a request and reports whether it may proceed.
func (l *Limits) Allow(tenant string) error {
	l.mu.Lock()
	st := l.state(tenant)
	l.mu.Unlock()

	// Take the in-flight slot first, so a refusal costs no rate token.
	if st.live != nil {
		select {
		case st.live <- struct{}{}:
		default:
			return fmt.Errorf("tenant %q already has %d requests in flight (limit %d)",
				tenant, l.maxLive, l.maxLive)
		}
	}
	if st.limiter != nil && !st.limiter.Allow() {
		if st.live != nil {
			<-st.live
		}
		return fmt.Errorf("tenant %q has used its request rate (limit %d per minute)",
			tenant, l.perMin)
	}
	return nil
}

// Release gives back a slot. Safe to call for a tenant Allow refused.
func (l *Limits) Release(tenant string) {
	l.mu.Lock()
	st := l.byTenant[tenant]
	l.mu.Unlock()
	if st != nil && st.live != nil {
		select {
		case <-st.live:
		default:
		}
	}
}
