package openwebhands

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

// Embed the unused methods so the test proves the startup deadline is not
// accidentally included in the budget sent to the browser's script evaluator.
type slowStartupTab struct {
	contracts.Tab
	delay      time.Duration
	startupErr error
	evalCalled bool
}

func (t *slowStartupTab) Ensure(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(t.delay):
		return t.startupErr
	}
}
func (t *slowStartupTab) Eval(ctx context.Context, _ string) (string, error) {
	t.evalCalled = true
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return `{"ok":true,"value":"ready","logs":[]}`, nil
}
func TestRunCodeStartupBudgetSeparateFromExecution(t *testing.T) {
	tab := &slowStartupTab{delay: 60 * time.Millisecond}
	p := &Page{tab: tab}
	result, err := p.RunCode(context.Background(), "return 'ready'", &RunCodeOptions{TimeoutMS: 20})
	if err != nil || result.Value != "ready" || !tab.evalCalled {
		t.Fatalf("startup consumed script deadline: %+v %v", result, err)
	}
}
func TestRunCodeStartupFailureNeverDispatches(t *testing.T) {
	tab := &slowStartupTab{startupErr: errors.New("browser unavailable")}
	p := &Page{tab: tab}
	_, err := p.RunCode(context.Background(), "return 42", nil)
	if err == nil || !strings.Contains(err.Error(), "browser/page not ready") || tab.evalCalled {
		t.Fatalf("unexpected dispatch: %v", err)
	}
}
func TestRunCodeStartupRespectsCallerDeadline(t *testing.T) {
	tab := &slowStartupTab{delay: time.Second}
	p := &Page{tab: tab}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	_, err := p.RunCode(ctx, "return 42", nil)
	if !errors.Is(err, context.DeadlineExceeded) || tab.evalCalled {
		t.Fatalf("expected caller deadline before script: %v", err)
	}
}
