package browser

import (
	"context"
	"testing"
	"time"

	"agentbrowser/contracts"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// These tests run against a real browser and are skipped unless
// AGENTBROWSER_LIVE_CDP is set to its websocket endpoint:
//
//	chromium --headless=new --no-sandbox --remote-debugging-port=9222 about:blank &
//	AGENTBROWSER_LIVE_CDP=ws://127.0.0.1:9222/devtools/browser/<id> go test -run TestLive -v ./...
//
// They exist because browser-level work was, for a long time, compile-verified
// and never run. This is the check that closes that gap.

func liveCDP(t *testing.T) string {
	t.Helper()
	cdp := contracts.Env("LIVE_CDP")
	if cdp == "" {
		t.Skip("set AGENTBROWSER_LIVE_CDP to a browser websocket endpoint to run")
	}
	return cdp
}

// TestLiveRodPageCreation isolates the transport: rod attaches to the browser
// and creates a page, with no agentbrowser code in the path. If this fails, the
// problem is rod against this Chrome, not our plumbing.
func TestLiveRodPageCreation(t *testing.T) {
	cdp := liveCDP(t)

	br := rod.New().ControlURL(cdp).Timeout(20 * time.Second)
	if err := br.Connect(); err != nil {
		t.Fatalf("rod connect: %v", err)
	}
	t.Log("connected to the browser endpoint")

	page, err := br.Page(proto.TargetCreateTarget{URL: "about:blank"})
	if err != nil {
		t.Fatalf("rod create page: %v", err)
	}
	t.Logf("created a page, target=%s", page.TargetID)

	if err := page.Navigate("data:text/html,<h1 id=t>live</h1>"); err != nil {
		t.Fatalf("rod navigate: %v", err)
	}
	el, err := page.Element("#t")
	if err != nil {
		t.Fatalf("rod find element: %v", err)
	}
	txt, err := el.Text()
	if err != nil {
		t.Fatalf("rod read text: %v", err)
	}
	if txt != "live" {
		t.Errorf("text = %q, want live", txt)
	}
	t.Logf("navigated and read %q", txt)
}

// TestLiveAttachNewTab covers our own attach path, split so a failure says
// whether creating a tab or navigating is what breaks.
func TestLiveAttachNewTab(t *testing.T) {
	cdp := liveCDP(t)
	ctx := context.Background()

	b := NewLightpandaBrowser(cdp)
	if err := b.Launch(ctx, contracts.LaunchConfig{Mode: "attach"}); err != nil {
		t.Fatalf("Launch: %v", err)
	}

	t.Run("newtab", func(t *testing.T) {
		tctx, cancel := context.WithTimeout(ctx, 25*time.Second)
		defer cancel()
		tab, err := b.NewTab(tctx)
		if err != nil {
			t.Fatalf("NewTab: %v", err)
		}
		t.Logf("tab=%s", tab.ID())
	})

	t.Run("navigate", func(t *testing.T) {
		tctx, cancel := context.WithTimeout(ctx, 25*time.Second)
		defer cancel()
		tab, err := b.NewTab(tctx)
		if err != nil {
			t.Fatalf("NewTab: %v", err)
		}
		if err := tab.Navigate(tctx, "data:text/html,<h1>live</h1>"); err != nil {
			t.Fatalf("Navigate: %v", err)
		}
		u, err := tab.URL(tctx)
		if err != nil {
			t.Fatalf("URL: %v", err)
		}
		t.Logf("url=%s", u)
	})
}
