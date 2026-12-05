package stagehand_test

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	stagehand "openwebhands/sdk"
)

// These tests drive a real Chrome or Chromium and are the only proof that the
// surface works end to end: a snapshot that produces XPaths, an action that
// clicks the element those XPaths name, and a value that lands in the field.
//
// They skip when no browser is on PATH, so a laptop without Chrome still runs
// `go test ./...`.

func findBrowser(t *testing.T) string {
	t.Helper()
	for _, name := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	t.Skip("no Chrome or Chromium on PATH")
	return ""
}

func live(t *testing.T) (*stagehand.Stagehand, *stagehand.Page) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping the browser test in -short mode")
	}
	bin := findBrowser(t)

	sh := stagehand.New(
		stagehand.WithExecPath(bin),
		stagehand.WithHeadless(true),
		stagehand.WithBrowserArgs("no-sandbox", "disable-dev-shm-usage"),
		stagehand.WithTimeout(30*time.Second),
	)
	ctx := context.Background()
	if err := sh.Init(ctx); err != nil {
		t.Fatalf("init: %v", err)
	}
	t.Cleanup(func() { _ = sh.Close(context.Background()) })

	page := sh.Page()
	if err := page.Goto(ctx, "about:blank"); err != nil {
		t.Fatalf("goto: %v", err)
	}
	html := `<h1>Sign in</h1>` +
		`<button onclick="window.__clicked=true">Sign in</button>` +
		`<a href="#docs">Docs</a>` +
		`<input aria-label="Email" oninput="window.__typed=this.value">` +
		`<select aria-label="Language"><option>en</option><option>fr</option></select>`
	js := fmt.Sprintf(`(() => { document.body.innerHTML = %s; return "ok"; })()`, strconv.Quote(html))
	if _, err := page.Evaluate(ctx, js); err != nil {
		t.Fatalf("write the test page: %v", err)
	}
	return sh, page
}

func TestSnapshotFindsTheControlsWithXPaths(t *testing.T) {
	sh, _ := live(t)
	ctx := context.Background()

	snap, err := sh.Page().Snapshot(ctx)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if len(snap.Actions) < 4 {
		t.Fatalf("found %d actions, want at least 4: %+v", len(snap.Actions), snap.Actions)
	}
	for _, a := range snap.Actions {
		if !strings.HasPrefix(a.Selector, "/html") {
			t.Errorf("selector %q is not an absolute XPath", a.Selector)
		}
		if a.Description == "" {
			t.Errorf("action with no description: %+v", a)
		}
	}
	if !strings.Contains(snap.Text, "Sign in") {
		t.Errorf("page text does not carry the heading: %q", snap.Text)
	}
}

func TestObservePicksTheNamedElement(t *testing.T) {
	sh, _ := live(t)
	ctx := context.Background()

	actions, err := sh.Observe(ctx, "click the Sign in button")
	if err != nil {
		t.Fatalf("observe: %v", err)
	}
	if len(actions) == 0 {
		t.Fatal("observe returned nothing for a button that is on the page")
	}
	if actions[0].Method != "click" {
		t.Errorf("method = %q; want click", actions[0].Method)
	}
	if !strings.Contains(actions[0].Description, "Sign in") {
		t.Errorf("top action = %q; want the Sign in button", actions[0].Description)
	}
}

func TestActClicksAndFills(t *testing.T) {
	sh, page := live(t)
	ctx := context.Background()

	res, err := sh.Act(ctx, "click the Sign in button")
	if err != nil {
		t.Fatalf("act click: %v", err)
	}
	if !res.Success {
		t.Fatalf("click failed: %s", res.Message)
	}
	if got, _ := page.Evaluate(ctx, "window.__clicked === true"); got != "true" {
		t.Fatalf("the button was not clicked (window.__clicked = %q)", got)
	}

	res, err = sh.Act(ctx, "fill the Email field with hi@example.com")
	if err != nil {
		t.Fatalf("act fill: %v", err)
	}
	if !res.Success {
		t.Fatalf("fill failed: %s", res.Message)
	}
	if got, _ := page.Evaluate(ctx, "document.querySelector('input').value"); got != "hi@example.com" {
		t.Fatalf("field value = %q; want hi@example.com", got)
	}
}

func TestActActionReplaysAnObservedSelector(t *testing.T) {
	sh, page := live(t)
	ctx := context.Background()

	actions, err := sh.Observe(ctx, "the Language dropdown")
	if err != nil || len(actions) == 0 {
		t.Fatalf("observe the dropdown: %v (%d actions)", err, len(actions))
	}
	action := actions[0]
	action.Method = "select"
	action.Arguments = []string{"fr"}

	res, err := sh.ActAction(ctx, action)
	if err != nil {
		t.Fatalf("act action: %v", err)
	}
	if !res.Success {
		t.Fatalf("select failed: %s", res.Message)
	}
	if got, _ := page.Evaluate(ctx, "document.querySelector('select').value"); got != "fr" {
		t.Fatalf("select value = %q; want fr", got)
	}
}

func TestActReportsNoMatchInsteadOfGuessing(t *testing.T) {
	sh, _ := live(t)
	ctx := context.Background()

	res, err := sh.Act(ctx, "click the refund button")
	if err != nil {
		t.Fatalf("act: %v", err)
	}
	if res.Success {
		t.Fatalf("act claimed success on an element that is not there: %s", res.Message)
	}
	if !strings.Contains(res.Message, "matches") {
		t.Errorf("message does not explain the miss: %q", res.Message)
	}
}

func TestExtractReadsTheFieldAndReportsWhatIsMissing(t *testing.T) {
	sh, _ := live(t)
	ctx := context.Background()

	if res, err := sh.Act(ctx, "fill the Email field with hi@example.com"); err != nil || !res.Success {
		t.Fatalf("fill first: %v %+v", err, res)
	}
	out, err := sh.Extract(ctx, "the email address", map[string]any{"email": "", "postcode": ""})
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if out.Data["email"] != "hi@example.com" {
		t.Errorf("email = %v; want the value that was typed", out.Data["email"])
	}
	if len(out.Missing) != 1 || out.Missing[0] != "postcode" {
		t.Errorf("missing = %v; want [postcode]", out.Missing)
	}
	if out.Material == "" {
		t.Error("material is empty; the caller's own model has nothing to read")
	}
}

func TestAgentRunsASequenceOfSteps(t *testing.T) {
	sh, page := live(t)
	ctx := context.Background()

	res, err := sh.Agent().Execute(ctx, "fill the Email field with a@b.com then click the Sign in button")
	if err != nil {
		t.Fatalf("agent: %v", err)
	}
	if !res.Success {
		t.Fatalf("agent failed at step %d: %s (plan %v)", res.Steps, res.Message, res.Plan)
	}
	if res.Steps != 2 {
		t.Errorf("steps = %d; want 2 (%v)", res.Steps, res.Plan)
	}
	if got, _ := page.Evaluate(ctx, "document.querySelector('input').value"); got != "a@b.com" {
		t.Errorf("field value = %q", got)
	}
	if got, _ := page.Evaluate(ctx, "window.__clicked === true"); got != "true" {
		t.Error("the button was not clicked by the second step")
	}
}

func TestCoordinateModesAreRefusedByName(t *testing.T) {
	sh, _ := live(t)
	if _, err := sh.Agent(stagehand.AgentConfig{Mode: "CUA"}).Execute(context.Background(), "do something"); err == nil {
		t.Fatal("CUA was accepted; it should be refused with a clear message")
	}
}
