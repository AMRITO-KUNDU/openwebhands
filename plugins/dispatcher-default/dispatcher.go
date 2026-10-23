// Package dispatcher is the default action dispatcher: it binds the action
// plugins to a mapper's handle map and wraps every action with a before/after
// page diff, so callers receive only what changed — the delta-only response that
// keeps token use low after the first page read.
package dispatcher

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"openwebhands/contracts"
	authPkg "openwebhands/plugins/action-auth"
	clickPkg "openwebhands/plugins/action-click"
	fillPkg "openwebhands/plugins/action-fill"
	formPkg "openwebhands/plugins/action-form"
	navigatePkg "openwebhands/plugins/action-navigate"
)

// Dispatcher implements contracts.ActionDispatcher.
type Dispatcher struct {
	Mapper contracts.PageMapper

	// lastState is what the caller last saw, used as the "before" of a delta so a
	// page is scanned once per action rather than twice.
	mu             sync.Mutex
	lastState      *contracts.PageState
	FillAction     *fillPkg.FillAction
	ClickAction    *clickPkg.ClickAction
	NavigateAction *navigatePkg.NavigateAction
	FormAction     *formPkg.FormAction
	AuthAction     *authPkg.AuthAction
}

// New wires the action plugins to a handle map (from a mapper) so refs resolve.
func New(handleMap map[string]string, m contracts.PageMapper) *Dispatcher {
	return &Dispatcher{
		Mapper:         m,
		FillAction:     &fillPkg.FillAction{HandleMap: handleMap},
		ClickAction:    &clickPkg.ClickAction{HandleMap: handleMap},
		NavigateAction: &navigatePkg.NavigateAction{},
		FormAction:     &formPkg.FormAction{HandleMap: handleMap},
		AuthAction:     &authPkg.AuthAction{},
	}
}

// withDelta runs an action and attaches the page delta it produced.
//
// The "before" state is the one the caller last saw, kept here, rather than a
// fresh scan: scanning the page twice per action doubles the cost on a heavy page
// and is how a bounded operation still exceeded its budget on a real site.
func (d *Dispatcher) withDelta(ctx context.Context, tab contracts.Tab, action func() (contracts.ActionResult, error)) (contracts.ActionResult, error) {
	before := contracts.PageState{}
	if d.Mapper != nil {
		d.mu.Lock()
		if d.lastState != nil {
			before = *d.lastState
		}
		d.mu.Unlock()
	}

	res, err := action()
	if err == nil && res.OK && d.Mapper != nil {
		// Ask the page whether anything moved before paying to find out. An
		// action that changed nothing — a click that missed, a fill on a field
		// that was already filled, a hover — used to cost a full snapshot and
		// accessibility pass to discover it had done nothing. One number answers
		// the same question, and the answer is usually no.
		if cr, ok := tab.(changeReporter); ok {
			if changed, cerr := cr.PageChanged(ctx); cerr == nil && !changed {
				res.Delta = &contracts.PageDelta{}
				return res, err
			}
		}
		if after, aerr := d.Mapper.Map(ctx, tab); aerr == nil {
			delta := d.Mapper.Diff(before, after)
			res.Delta = &delta
			d.mu.Lock()
			d.lastState = &after
			d.mu.Unlock()
		}
	}
	return res, err
}

// Fill implements contracts.ActionDispatcher.Fill.
// changeReporter is implemented by a tab that can say whether the page moved
// since the last time it was asked. A tab that cannot is simply re-scanned.
type changeReporter interface {
	PageChanged(context.Context) (bool, error)
}

// withHeal runs an action, and — if it fails in the shape of a handle that has
// died — re-finds the element by the name it had and tries once more.
//
// A page that re-renders between a look and an action leaves the caller holding a
// handle that still exists but no longer points anywhere. That is not a mistake
// the caller made, and it is the most common way a real flow breaks, so it is
// worth one re-find before giving up.
func (d *Dispatcher) withHeal(ctx context.Context, tab contracts.Tab, handle string,
	run func(string) (contracts.ActionResult, error)) (contracts.ActionResult, error) {

	res, err := run(handle)
	if err != nil || res.OK || d.Mapper == nil || !looksStale(res.Message) {
		return res, err
	}
	healed, ok := d.Mapper.Heal(ctx, tab, handle)
	if !ok || healed == handle {
		return res, err
	}
	again, againErr := run(healed)
	if againErr == nil && again.OK {
		again.Message += " (re-found after the page changed)"
	}
	return again, againErr
}

// looksStale reports whether a failure is the shape of a dead handle rather than a
// real problem with the page. Healing is only worth trying for the former:
// re-finding an occluded button just finds the same occluded button.
func looksStale(msg string) bool {
	m := strings.ToLower(msg)
	for _, s := range []string{"not found", "no element", "no matches", "stale", "no longer"} {
		if strings.Contains(m, s) {
			return true
		}
	}
	return false
}

func (d *Dispatcher) Fill(ctx context.Context, tab contracts.Tab, handle string, value string) (contracts.ActionResult, error) {
	return d.withHeal(ctx, tab, handle, func(h string) (contracts.ActionResult, error) {
		return d.withDelta(ctx, tab, func() (contracts.ActionResult, error) {
			return d.FillAction.Fill(ctx, tab, h, value)
		})
	})
}

// Click implements contracts.ActionDispatcher.Click.
func (d *Dispatcher) Click(ctx context.Context, tab contracts.Tab, handle string) (contracts.ActionResult, error) {
	return d.withHeal(ctx, tab, handle, func(h string) (contracts.ActionResult, error) {
		return d.withDelta(ctx, tab, func() (contracts.ActionResult, error) {
			return d.ClickAction.Click(ctx, tab, h)
		})
	})
}

// Hover implements contracts.ActionDispatcher.Hover.
func (d *Dispatcher) Hover(ctx context.Context, tab contracts.Tab, handle string) (contracts.ActionResult, error) {
	return d.withHeal(ctx, tab, handle, func(h string) (contracts.ActionResult, error) {
		return d.withDelta(ctx, tab, func() (contracts.ActionResult, error) {
			return d.ClickAction.Hover(ctx, tab, h)
		})
	})
}

// Keys implements contracts.ActionDispatcher.Keys.
func (d *Dispatcher) Keys(ctx context.Context, tab contracts.Tab, spec string) (contracts.ActionResult, error) {
	return d.withDelta(ctx, tab, func() (contracts.ActionResult, error) {
		return d.ClickAction.Keys(ctx, tab, spec)
	})
}

// Scroll implements contracts.ActionDispatcher.Scroll. It is not wrapped in a
// delta: scrolling does not change the page, only what part of it is on screen.
func (d *Dispatcher) Scroll(ctx context.Context, tab contracts.Tab, dx, dy float64) (contracts.ActionResult, error) {
	if d.NavigateAction == nil {
		return contracts.ActionResult{OK: false, Message: "no navigate action"}, nil
	}
	return d.NavigateAction.Scroll(ctx, tab, dx, dy)
}

// Drag implements contracts.ActionDispatcher.Drag.
func (d *Dispatcher) Drag(ctx context.Context, tab contracts.Tab, handle string, dx, dy float64) (contracts.ActionResult, error) {
	return d.withHeal(ctx, tab, handle, func(h string) (contracts.ActionResult, error) {
		return d.withDelta(ctx, tab, func() (contracts.ActionResult, error) {
			return d.ClickAction.Drag(ctx, tab, h, dx, dy)
		})
	})
}

// Navigate implements contracts.ActionDispatcher.Navigate.
func (d *Dispatcher) Navigate(ctx context.Context, tab contracts.Tab, url string) (contracts.ActionResult, error) {
	return d.withDelta(ctx, tab, func() (contracts.ActionResult, error) {
		return d.NavigateAction.Navigate(ctx, tab, url)
	})
}

// Select implements contracts.ActionDispatcher.Select.
func (d *Dispatcher) Select(ctx context.Context, tab contracts.Tab, handle string, value string) (contracts.ActionResult, error) {
	return d.withHeal(ctx, tab, handle, func(h string) (contracts.ActionResult, error) {
		return d.withDelta(ctx, tab, func() (contracts.ActionResult, error) {
			return d.FormAction.Select(ctx, tab, h, value)
		})
	})
}

// Check implements contracts.ActionDispatcher.Check.
func (d *Dispatcher) Check(ctx context.Context, tab contracts.Tab, handle string, checked bool) (contracts.ActionResult, error) {
	return d.withHeal(ctx, tab, handle, func(h string) (contracts.ActionResult, error) {
		return d.withDelta(ctx, tab, func() (contracts.ActionResult, error) {
			return d.FormAction.Check(ctx, tab, h, checked)
		})
	})
}

// Upload implements contracts.ActionDispatcher.Upload.
func (d *Dispatcher) Upload(ctx context.Context, tab contracts.Tab, handle string, path string) (contracts.ActionResult, error) {
	return d.withHeal(ctx, tab, handle, func(h string) (contracts.ActionResult, error) {
		return d.withDelta(ctx, tab, func() (contracts.ActionResult, error) {
			return d.FormAction.Upload(ctx, tab, h, path)
		})
	})
}

// Submit implements contracts.ActionDispatcher.Submit.
func (d *Dispatcher) Submit(ctx context.Context, tab contracts.Tab, handle string) (contracts.ActionResult, error) {
	return d.withHeal(ctx, tab, handle, func(h string) (contracts.ActionResult, error) {
		return d.withDelta(ctx, tab, func() (contracts.ActionResult, error) {
			return d.FormAction.Submit(ctx, tab, h)
		})
	})
}

// Eval runs a JavaScript expression and returns its value.
func (d *Dispatcher) Eval(ctx context.Context, tab contracts.Tab, script string) (string, error) {
	return tab.Eval(ctx, script)
}

// Extract pulls named fields out of the page by CSS selector, returning JSON.
// This is the deterministic (no-LLM) half of structured extraction.
func (d *Dispatcher) Extract(ctx context.Context, tab contracts.Tab, fieldsJSON string) (string, error) {
	// Marshal the field map and parse it in the page, rather than splicing the raw
	// text into the script: a selector that contained a quote or backtick could
	// otherwise change what the script means.
	encoded, err := json.Marshal(fieldsJSON)
	if err != nil {
		return "", fmt.Errorf("extract: %w", err)
	}
	js := fmt.Sprintf(`() => {
		const f = JSON.parse(%s); const o = {};
		for (const k in f) {
			const el = document.querySelector(f[k]);
			o[k] = el ? ((el.value !== undefined && el.value !== '') ? el.value : (el.textContent || '')).trim() : null;
		}
		return JSON.stringify(o);
	}`, string(encoded))
	return tab.Eval(ctx, js)
}

// Assert evaluates a JavaScript condition and reports PASS or FAIL.
func (d *Dispatcher) Assert(ctx context.Context, tab contracts.Tab, condition string) (contracts.ActionResult, error) {
	js := fmt.Sprintf(`() => ( %s ) ? "1" : "0"`, condition)
	out, err := tab.Eval(ctx, js)
	if err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, err
	}
	if strings.TrimSpace(out) == "1" {
		return contracts.ActionResult{OK: true, Message: "PASS"}, nil
	}
	return contracts.ActionResult{OK: false, Message: "FAIL"}, nil
}

// Act runs a sequence of actions in one call and reports what each did.
func (d *Dispatcher) Act(ctx context.Context, tab contracts.Tab, steps []contracts.Step) ([]contracts.StepResult, error) {
	if len(steps) == 0 {
		return nil, fmt.Errorf("no steps given")
	}
	out := make([]contracts.StepResult, 0, len(steps))
	for i, st := range steps {
		res := contracts.StepResult{Index: i, Action: st.Action}
		var err error
		var ar contracts.ActionResult
		switch strings.ToLower(strings.TrimSpace(st.Action)) {
		case "click":
			ar, err = d.Click(ctx, tab, st.Target)
		case "fill":
			ar, err = d.Fill(ctx, tab, st.Target, st.Value)
		case "select":
			ar, err = d.Select(ctx, tab, st.Target, st.Value)
		case "check":
			ar, err = d.Check(ctx, tab, st.Target, !strings.EqualFold(st.Value, "false"))
		case "uncheck":
			ar, err = d.Check(ctx, tab, st.Target, false)
		case "navigate", "open":
			ar, err = d.Navigate(ctx, tab, st.Value)
		case "submit":
			ar, err = d.Submit(ctx, tab, st.Target)
		case "upload":
			ar, err = d.Upload(ctx, tab, st.Target, st.Value)
		case "eval":
			var got string
			got, err = d.Eval(ctx, tab, st.Value)
			res.OK, res.Detail = err == nil, got
		case "wait":
			// A step that waits for a condition, so a batch can be written the way
			// a person reads a form: fill, fill, wait for the total, submit.
			err = tab.WaitFor(ctx, st.Value, 10*time.Second)
			res.OK = err == nil
		default:
			err = fmt.Errorf("unknown action %q", st.Action)
		}
		if st.Action != "eval" && st.Action != "wait" {
			res.OK, res.Detail = ar.OK, ar.Message
		}
		if err != nil {
			res.OK, res.Detail = false, err.Error()
		}
		out = append(out, res)
		if !res.OK {
			return out, nil
		}
	}
	return out, nil
}

// TOTP generates a 2FA code from a base32 secret.
func (d *Dispatcher) TOTP(secret string) (string, error) {
	if d.AuthAction == nil {
		return "", fmt.Errorf("auth action not configured")
	}
	return d.AuthAction.TOTP(secret)
}
