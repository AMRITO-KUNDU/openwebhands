package browser

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	"openwebhands/contracts"
	formaction "openwebhands/plugins/action-form"
)

// These tests run against a real browser and are skipped unless
// OPENWEBHANDS_LIVE_CDP is set to its websocket endpoint:
//
//	chromium --headless=new --no-sandbox --remote-debugging-port=9222 about:blank &
//	OPENWEBHANDS_LIVE_CDP=ws://127.0.0.1:9222/devtools/browser/<id> go test -run TestLive -v ./...
//
// They exist because browser-level work was, for a long time, compile-verified
// and never run. This is the check that closes that gap.

func liveCDP(t *testing.T) string {
	t.Helper()
	cdp := contracts.Env("LIVE_CDP")
	if cdp == "" {
		t.Skip("set OPENWEBHANDS_LIVE_CDP to a browser websocket endpoint to run")
	}
	return cdp
}

// TestLiveRodPageCreation isolates the transport: rod attaches to the browser
// and creates a page, with no openwebhands code in the path. If this fails, the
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

	b := NewCDPBrowser(cdp)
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

func TestLiveAccessibleNameLookupAndScrolledClick(t *testing.T) {
	cdp := liveCDP(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	b := NewCDPBrowser(cdp)
	if err := b.Launch(ctx, contracts.LaunchConfig{Mode: "attach"}); err != nil {
		t.Fatalf("Launch: %v", err)
	}
	tab, err := b.NewTab(ctx)
	if err != nil {
		t.Fatalf("NewTab: %v", err)
	}
	defer tab.Close(context.Background())
	html := `<!doctype html><html><body>
		<label for="year">Enter four digit year</label><input id="year">
		<input id="original" type="radio"><label for="original">Submission date (original)</label>
		<span id="search-label">Search collection</span><input id="search" aria-labelledby="search-label">
		<label for="replace">Existing query</label><input id="replace" value="old default query">
			<label for="language">Language</label><select id="language"><option value="any">Any</option><option value="fr">French</option><option value="en">English</option></select>
			<a href="#book" aria-labelledby="book-label"><img alt="decorative icon"></a><span id="book-label">Book record</span>
			<a id="ax-name-link" href="#ax-target"><span aria-hidden="true">Decorative label</span><span>Exact accessible title</span></a>
			<a id="card-link" href="#article"><div><h2>Card article title</h2><p>This long summary and metadata make the full anchor name much longer than its visible heading.</p></div></a>
			<button id="far" style="margin-top:1200px" onclick="window.__farClicked=true">Far action</button>
			<div id="non-string-type"></div><script>document.getElementById('non-string-type').type = {};</script>
			<div role="listbox" aria-label="Airport suggestions"><div id="airport-option" role="option" onclick="window.__airportSelected=true">Netaji Subhash Chandra Bose International Airport CCU</div></div>
		</body></html>`
	dataURL := "data:text/html;base64," + base64.StdEncoding.EncodeToString([]byte(html))
	if err := tab.Navigate(ctx, dataURL); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	cdpTab, ok := tab.(*CDPTab)
	if !ok {
		t.Fatal("NewTab did not return a CDPTab")
	}
	for _, tc := range []struct{ role, name string }{
		{"textbox", "Enter four digit year"},
		{"radio", "Submission date (original)"},
		{"textbox", "Search collection"},
		{"link", "Book record"},
		{"link", "Exact accessible title"},
		{"link", "Card article title"},
	} {
		if _, err := cdpTab.findByRoleName(ctx, tc.role, tc.name, 1); err != nil {
			t.Errorf("findByRoleName(%q, %q): %v", tc.role, tc.name, err)
		}
	}
	axLink, err := cdpTab.findByRoleName(ctx, "link", "Exact accessible title", 1)
	if err != nil {
		t.Fatalf("resolve exact native AX link: %v", err)
	}
	id, err := axLink.Attribute("id")
	if err != nil || id == nil || *id != "ax-name-link" {
		t.Fatalf("resolved AX link id = %v, err=%v; want ax-name-link", id, err)
	}
	// DeepScan visits every DOM element. The custom object-valued .type above
	// locks in safe handling of pages that shadow the usual string property.
	deep, err := cdpTab.DeepScan(ctx)
	if err != nil {
		t.Fatalf("DeepScan: %v", err)
	}
	foundCard := false
	for _, el := range deep {
		if el.Role == "link" && el.Name == "Card article title" {
			foundCard = true
			break
		}
	}
	if !foundCard {
		t.Fatalf("DeepScan did not expose the link with its concise heading label: %+v", deep)
	}
	foundAirportOption := false
	for _, el := range deep {
		if el.Role == "option" && el.Name == "Netaji Subhash Chandra Bose International Airport CCU" {
			foundAirportOption = true
			break
		}
	}
	if !foundAirportOption {
		t.Fatalf("DeepScan did not expose the visible ARIA option: %+v", deep)
	}
	if err := cdpTab.Act(ctx, "ax:textbox|Existing query", func(el contracts.Actable) error {
		return el.Input(ctx, "replacement query")
	}); err != nil {
		t.Fatalf("replace existing field value: %v", err)
	}
	actual, err := tab.Eval(ctx, "document.querySelector('#replace').value")
	if err != nil || actual != "replacement query" {
		t.Fatalf("replaced field value = %q, err=%v; want replacement query", actual, err)
	}
	selectAction := &formaction.FormAction{HandleMap: map[string]string{"1": "ax:combobox|Language"}}
	selected, err := selectAction.Select(ctx, cdpTab, "1", "en")
	if err != nil || !selected.OK {
		t.Fatalf("select exact language value: result=%+v err=%v", selected, err)
	}
	actual, err = tab.Eval(ctx, "document.querySelector('#language').value")
	if err != nil || actual != "en" {
		t.Fatalf("selected language value = %q, err=%v; want en", actual, err)
	}
	if err := cdpTab.Act(ctx, "ax:button|Far action", func(el contracts.Actable) error {
		if err := el.ScrollIntoView(ctx); err != nil {
			return err
		}
		return cdpTab.ClickAt(ctx, el)
	}); err != nil {
		t.Fatalf("scrolled click: %v", err)
	}
	clicked, err := tab.Eval(ctx, "window.__farClicked === true")
	if err != nil || clicked != "true" {
		t.Fatalf("far click state = %q, err=%v; want true", clicked, err)
	}
}

// TestLiveIsolatedTenantContextsDoNotShareCookies uses a real Chromium instance
// to verify that tenant workspaces do not share cookies through the default context.
func TestLiveIsolatedTenantContextsDoNotShareCookies(t *testing.T) {
	cdp := liveCDP(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/set" {
			http.SetCookie(w, &http.Cookie{Name: "tenant", Value: r.URL.Query().Get("id"), Path: "/"})
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()

	b := NewCDPBrowser(cdp)
	if err := b.Launch(ctx, contracts.LaunchConfig{Mode: "attach"}); err != nil {
		t.Fatalf("Launch: %v", err)
	}
	defer func() { _ = b.Close(context.Background()) }()

	first, err := b.NewIsolatedTab(ctx)
	if err != nil {
		t.Fatal(err)
	}
	second, err := b.NewIsolatedTab(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close(context.Background())
	defer second.Close(context.Background())

	if err := first.Navigate(ctx, server.URL+"/set?id=first"); err != nil {
		t.Fatalf("first tenant navigate: %v", err)
	}
	if err := second.Navigate(ctx, server.URL); err != nil {
		t.Fatalf("second tenant navigate: %v", err)
	}

	readTenantCookie := func(tab contracts.Tab) string {
		cdpTab := tab.(*CDPTab)
		cookies, err := cdpTab.Page.Cookies([]string{server.URL})
		if err != nil {
			t.Fatalf("read tenant cookie: %v", err)
		}
		for _, cookie := range cookies {
			if cookie.Name == "tenant" {
				return cookie.Value
			}
		}
		return ""
	}
	if got := readTenantCookie(second); got != "" {
		t.Fatalf("second tenant inherited first tenant cookie %q", got)
	}

	if err := second.Navigate(ctx, server.URL+"/set?id=second"); err != nil {
		t.Fatalf("second tenant set cookie: %v", err)
	}
	if got := readTenantCookie(first); got != "first" {
		t.Fatalf("first tenant cookie = %q, want first", got)
	}
	if got := readTenantCookie(second); got != "second" {
		t.Fatalf("second tenant cookie = %q, want second", got)
	}
}
