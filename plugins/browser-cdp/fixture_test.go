package browser

// A browser-level test: the one thing the tree stopped proving.
//
// Six harnesses were deleted when the CLI verbs, the daemon and the HTTP
// transport went, and with them every check that this thing can actually look at
// a page and click a control. What remained was an MCP handshake test, which
// passes whether or not the driver works.
//
// This drives the real driver against the fixtures in ../../fixtures. It is
// skipped when no Chromium is installed, so a machine without a browser still
// runs the rest of the suite.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

// fixtureServer serves ../../fixtures so the browser sees real http:// URLs.
func fixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	dir, err := filepath.Abs("../../fixtures")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "login.html")); err != nil {
		t.Skipf("fixtures not found at %s: %v", dir, err)
	}
	srv := httptest.NewServer(http.FileServer(http.Dir(dir)))
	t.Cleanup(srv.Close)
	return srv
}

// launchForTest starts a headless Chromium with a throwaway profile.
func launchForTest(t *testing.T, ctx context.Context) *CDPBrowser {
	t.Helper()
	bin := os.Getenv("OPENWEBHANDS_EXECUTABLE_PATH")
	for _, name := range []string{"chromium", "chromium-browser", "google-chrome", "chrome"} {
		if bin != "" {
			break
		}
		if p, err := exec.LookPath(name); err == nil {
			bin = p
			break
		}
	}
	if bin == "" {
		t.Skip("no Chromium on PATH; skipping the browser test")
	}
	b := NewCDPBrowser("")
	if err := b.Launch(ctx, contracts.LaunchConfig{
		Headless:    true,
		ExecPath:    bin,
		Mode:        "launch",
		UserDataDir: t.TempDir(),
		ExtraArgs:   strings.Fields(os.Getenv("OPENWEBHANDS_ARGS")),
	}); err != nil {
		t.Skipf("cannot launch %s: %v", bin, err)
	}
	t.Cleanup(func() { _ = b.Close(context.Background()) })
	return b
}

// TestFixtureLookAndClick is the loop the product exists for: look at a page,
// find a control by the words on it, click it, see that the page changed.
func TestFixtureLookAndClick(t *testing.T) {
	if testing.Short() {
		t.Skip("browser fixture is not a unit test")
	}
	srv := fixtureServer(t)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	b := launchForTest(t, ctx)
	tab, err := b.NewTab(ctx)
	if err != nil {
		t.Fatalf("new tab: %v", err)
	}
	if err := tab.Navigate(ctx, srv.URL+"/login.html"); err != nil {
		t.Fatalf("navigate: %v", err)
	}
	_ = tab.WaitLoad(ctx, 15*time.Second)

	// The page as an agent sees it: controls, by the name a person reads.
	// DeepScan is the driver's own capability, not part of contracts.Tab
	// surface, so the test asks the concrete type for it.
	cdpTab, ok := tab.(*CDPTab)
	if !ok {
		t.Fatalf("NewTab returned %T; want *CDPTab", tab)
	}
	deep, err := cdpTab.DeepScan(ctx)
	if err != nil {
		t.Fatalf("deep scan: %v", err)
	}
	var haveEmail, haveSignIn bool
	for _, d := range deep {
		switch strings.ToLower(strings.TrimSpace(d.Name)) {
		case "email":
			haveEmail = true
		case "sign in":
			haveSignIn = true
		}
	}
	if !haveEmail || !haveSignIn {
		var names []string
		for _, d := range deep {
			names = append(names, d.Role+"="+d.Name)
		}
		t.Fatalf("scan missed the form: email=%v signin=%v\nfound: %s",
			haveEmail, haveSignIn, strings.Join(names, ", "))
	}

	// Fill by name, then click by name. This is the whole product in two calls.
	email, err := tab.ResolveElement(ctx, "ax:textbox|Email")
	if err != nil {
		t.Fatalf("resolve email: %v", err)
	}
	if err := email.Input(ctx, "someone@example.com"); err != nil {
		t.Fatalf("type into email: %v", err)
	}
	// The fixture marks both fields required, so the browser will block the
	// submit until both are filled — the same wall an agent hits on a real form.
	pass, err := tab.ResolveElement(ctx, "ax:textbox|Password")
	if err != nil {
		t.Fatalf("resolve password: %v", err)
	}
	if err := pass.Input(ctx, "correct horse battery staple"); err != nil {
		t.Fatalf("type into password: %v", err)
	}

	submit, err := tab.ResolveElement(ctx, "ax:button|Sign in")
	if err != nil {
		t.Fatalf("resolve submit: %v", err)
	}
	if err := submit.Click(ctx); err != nil {
		t.Fatalf("click submit: %v", err)
	}

	// The fixture sets this on submit. Waiting for it is the honest check: the
	// click has to have reached the page, not merely been dispatched.
	if err := tab.WaitFor(ctx, "window.__loggedIn === true", 10*time.Second); err != nil {
		got, _ := tab.Eval(ctx, "document.getElementById('done') && !document.getElementById('done').hidden")
		t.Fatalf("the form never submitted (done visible: %s): %v", got, err)
	}
}
