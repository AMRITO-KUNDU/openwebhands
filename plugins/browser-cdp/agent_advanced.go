package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/go-rod/rod"
	"math"
	"net/url"
	"strconv"
)

type nativeCommand struct {
	t   *CDPTab
	ctx context.Context
}

func newNativeCommand(t *CDPTab, ctx context.Context) nativeCommand { return nativeCommand{t, ctx} }
func (n nativeCommand) call(method string, params map[string]any) (json.RawMessage, error) {
	return n.t.CallCDP(n.ctx, method, params)
}
func (n nativeCommand) done(method string, params map[string]any) (map[string]any, error) {
	_, err := n.call(method, params)
	return map[string]any{"completed": 1}, err
}
func (n nativeCommand) invalid(usage string) (map[string]any, error) {
	return nil, fmt.Errorf("usage: %s", usage)
}
func (n nativeCommand) number(s string) (float64, error) {
	v, e := strconv.ParseFloat(s, 64)
	if e != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("invalid number %q", s)
	}
	return v, nil
}

type nativeExecutor func(*CDPTab, context.Context, string, []string, map[string]string) (map[string]any, error)

func nativePlugin(name string, execute nativeExecutor, specs ...contracts.CommandSpec) contracts.CommandPlugin {
	return contracts.CommandPlugin{Name: name, Commands: specs, Execute: func(ctx context.Context, tab contracts.Tab, request contracts.CommandRequest) (map[string]any, error) {
		t, ok := tab.(*CDPTab)
		if !ok {
			return nil, fmt.Errorf("plugin %s requires CDP driver", name)
		}
		if err := t.Ensure(ctx); err != nil {
			return nil, err
		}
		return execute(t, ctx, request.Name, request.Args, request.Options)
	}}
}
func spec(name string) contracts.CommandSpec { return contracts.CommandSpec{Name: name} }
func (t *CDPTab) CommandPlugins() []contracts.CommandPlugin {
	return []contracts.CommandPlugin{
		nativePlugin("evaluation", (*CDPTab).advancedEvaluation, contracts.CommandSpec{Name: "eval", RequiresCode: true}, contracts.CommandSpec{Name: "wait-fn", RequiresCode: true}, spec("wait-load")),
		nativePlugin("frames", (*CDPTab).advancedFrames, spec("frame"), spec("frame-meta"), spec("cdp-url")),
		nativePlugin("emulation", (*CDPTab).advancedEmulation, spec("set")),
		nativePlugin("storage", (*CDPTab).advancedStorage, spec("state-save"), spec("state-load"), spec("cookies"), spec("storage")),
		nativePlugin("observation", (*CDPTab).advancedObservation, spec("console"), spec("errors"), spec("network")),
		nativePlugin("diagnostics", (*CDPTab).advancedDiagnostics, spec("trace"), spec("profiler")),
		nativePlugin("input", (*CDPTab).advancedInput, spec("mouse"), spec("keydown"), spec("keyup"), spec("highlight")),
	}
}

// Resolve the selected frame by backend identity on each command, never by
// positional selector. A replaced or navigated frame fails closed.
func (t *CDPTab) agentPage(ctx context.Context) (*rod.Page, error) {
	page := t.Page.Context(ctx)
	for _, id := range t.agentFrameChain {
		var e error
		page, e = frameByBackend(page, id)
		if e != nil {
			return nil, fmt.Errorf("selected frame is stale; use frame main")
		}
	}
	if len(t.agentFrameChain) > 0 {
		doc, e := documentIdentity(page)
		if e != nil || doc != t.agentFrameDocument {
			return nil, fmt.Errorf("selected frame is stale; use frame main")
		}
	}
	return page, nil
}

func (t *CDPTab) agentOrigin(ctx context.Context) (string, error) {
	page, e := t.agentPage(ctx)
	if e != nil {
		return "", e
	}
	r, e := page.Eval(`()=>location.href`)
	if e != nil {
		return "", e
	}
	parsed, e := url.Parse(r.Value.Str())
	if e != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return "", fmt.Errorf("storage requires an HTTP(S) origin")
	}
	return parsed.Scheme + "://" + parsed.Host, nil
}
