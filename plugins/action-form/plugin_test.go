package form

import (
	"context"
	"errors"
	"strings"
	"testing"

	"openwebhands/contracts"
)

type selectCall struct {
	values []string
	by     contracts.SelectorType
}

type selectTestElement struct {
	contracts.Actable
	calls        []selectCall
	cssErr       error
	textErr      error
	verify       bool
	verifyErr    error
	verifyScript string
}

func (e *selectTestElement) WaitVisible(context.Context) error { return nil }
func (e *selectTestElement) WaitEnabled(context.Context) error { return nil }
func (e *selectTestElement) Select(_ context.Context, values []string, by contracts.SelectorType) error {
	copyValues := append([]string(nil), values...)
	e.calls = append(e.calls, selectCall{values: copyValues, by: by})
	if by == contracts.SelectorCSS {
		return e.cssErr
	}
	return e.textErr
}
func (e *selectTestElement) EvalBool(_ context.Context, script string) (bool, error) {
	e.verifyScript = script
	return e.verify, e.verifyErr
}

type selectTestTab struct {
	contracts.Tab
	el contracts.Actable
}

func (t *selectTestTab) Ensure(context.Context) error { return nil }
func (t *selectTestTab) ResolveElement(context.Context, string) (contracts.Actable, error) {
	return t.el, nil
}

func TestSelectPrefersExactOptionValue(t *testing.T) {
	el := &selectTestElement{verify: true}
	a := &FormAction{HandleMap: map[string]string{"1": "select"}}
	res, err := a.Select(context.Background(), &selectTestTab{el: el}, "1", "en")
	if err != nil || !res.OK {
		t.Fatalf("Select() = (%+v, %v), want success", res, err)
	}
	if len(el.calls) != 1 || el.calls[0].by != contracts.SelectorCSS || len(el.calls[0].values) != 1 || el.calls[0].values[0] != `[value="en"]` {
		t.Fatalf("selection calls = %+v, want exact [value=\"en\"] first", el.calls)
	}
	if !strings.Contains(el.verifyScript, `o.value === "en"`) {
		t.Fatalf("verification script = %q, want exact option value check", el.verifyScript)
	}
}

func TestSelectFallsBackToExactVisibleText(t *testing.T) {
	el := &selectTestElement{cssErr: errors.New("value not found"), verify: true}
	a := &FormAction{HandleMap: map[string]string{"1": "select"}}
	res, err := a.Select(context.Background(), &selectTestTab{el: el}, "1", "English")
	if err != nil || !res.OK {
		t.Fatalf("Select() = (%+v, %v), want visible-text success", res, err)
	}
	if len(el.calls) != 2 || el.calls[1].by != contracts.SelectorText || el.calls[1].values[0] != "English" {
		t.Fatalf("selection calls = %+v, want exact text fallback", el.calls)
	}
	if !strings.Contains(el.verifyScript, "textContent.trim()") || !strings.Contains(el.verifyScript, `=== "English"`) {
		t.Fatalf("verification script = %q, want exact text check", el.verifyScript)
	}
}

func TestSelectDoesNotClaimSuccessWhenReadbackMismatches(t *testing.T) {
	el := &selectTestElement{verify: false}
	a := &FormAction{HandleMap: map[string]string{"1": "select"}}
	res, err := a.Select(context.Background(), &selectTestTab{el: el}, "1", "en")
	if err != nil || res.OK {
		t.Fatalf("Select() = (%+v, %v), want unverified failure", res, err)
	}
	if len(el.calls) != 1 {
		t.Fatalf("calls = %+v, want no unsafe text fallback after mismatched value readback", el.calls)
	}
}
