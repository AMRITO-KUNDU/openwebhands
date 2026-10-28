package fill

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"openwebhands/contracts"
)

type fillTestTab struct {
	contracts.Tab
	el        contracts.Actable
	ensureErr error
	actErr    error
}

func (t *fillTestTab) Ensure(context.Context) error { return t.ensureErr }
func (t *fillTestTab) Act(ctx context.Context, _ string, fn func(contracts.Actable) error) error {
	if t.actErr != nil {
		return t.actErr
	}
	return fn(t.el)
}

type fillTestElement struct {
	contracts.Actable
	value      string
	accept     bool
	focusErr   error
	inputErr   error
	verifyErr  error
	verifyExpr string
}

func (e *fillTestElement) Focus(context.Context) error { return e.focusErr }
func (e *fillTestElement) Input(_ context.Context, value string) error {
	if e.inputErr != nil {
		return e.inputErr
	}
	if e.accept {
		e.value = value
	}
	return nil
}
func (e *fillTestElement) EvalBool(_ context.Context, script string) (bool, error) {
	e.verifyExpr = script
	if e.verifyErr != nil {
		return false, e.verifyErr
	}
	return e.value == "fixture expected", nil
}

func TestFillVerifiesLiveValue(t *testing.T) {
	el := &fillTestElement{accept: true}
	a := &FillAction{HandleMap: map[string]string{"1": "ax:textbox|Search"}}
	res, err := a.Fill(context.Background(), &fillTestTab{el: el}, "1", "fixture expected")
	if err != nil || !res.OK || res.Message != "filled and verified" {
		t.Fatalf("Fill() = (%+v, %v), want verified success", res, err)
	}
	if el.verifyExpr != verificationScript("fixture expected") {
		t.Fatalf("verification expression = %q", el.verifyExpr)
	}
}

func TestFillReportsFrameworkRejectedValue(t *testing.T) {
	const secret = "fixture expected"
	el := &fillTestElement{accept: false}
	a := &FillAction{HandleMap: map[string]string{"1": "ax:textbox|Search"}}
	res, err := a.Fill(context.Background(), &fillTestTab{el: el}, "1", secret)
	if err != nil || res.OK {
		t.Fatalf("Fill() = (%+v, %v), want an unverified failure", res, err)
	}
	if !strings.Contains(res.Message, "not verified") {
		t.Fatalf("message = %q, want explicit verification failure", res.Message)
	}
	if strings.Contains(res.Message, secret) {
		t.Fatalf("failure message disclosed the requested value: %q", res.Message)
	}
}

func TestFillDoesNotClaimSuccessWhenReadbackFails(t *testing.T) {
	el := &fillTestElement{accept: true, verifyErr: errors.New("readback unavailable")}
	a := &FillAction{HandleMap: map[string]string{"1": "ax:textbox|Search"}}
	res, err := a.Fill(context.Background(), &fillTestTab{el: el}, "1", "fixture expected")
	if err != nil || res.OK {
		t.Fatalf("Fill() = (%+v, %v), want readback failure", res, err)
	}
	if !strings.Contains(res.Message, "could not be verified") || !strings.Contains(res.Message, "readback unavailable") {
		t.Fatalf("message = %q, want readback diagnostic", res.Message)
	}
}

func TestVerificationScriptEscapesRequestedText(t *testing.T) {
	value := "quoted \"value\"\\ line\nnext"
	script := verificationScript(value)
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(script, string(encoded)) {
		t.Fatalf("script does not contain the JSON-escaped expected value %s: %s", encoded, script)
	}
}
