package mapper

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"openwebhands/contracts"
	browser "openwebhands/plugins/browser-cdp"
	dispatcher "openwebhands/plugins/dispatcher-default"
)

// TestLiveLongSiblingListsRemainFindable covers real Chromium behavior. The
// outline may summarize repeated siblings, but native target discovery must
// still expose every visible link, including one after both historical limits.
func TestLiveLongSiblingListsRemainFindable(t *testing.T) {
	endpoint := contracts.Env("LIVE_CDP")
	if endpoint == "" {
		t.Skip("set OPENWEBHANDS_LIVE_CDP to run the Chromium regression")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	b := browser.NewCDPBrowser(endpoint)
	if err := b.Launch(ctx, contracts.LaunchConfig{Mode: "attach"}); err != nil {
		t.Fatalf("Launch: %v", err)
	}
	tab, err := b.NewTab(ctx)
	if err != nil {
		t.Fatalf("NewTab: %v", err)
	}
	defer tab.Close(context.Background())

	var html strings.Builder
	html.WriteString(`<!doctype html><html><body><a href="#history" title="Past revisions of this page">View history</a><main><nav>`)
	for i := 0; i < 120; i++ {
		fmt.Fprintf(&html, `<a href="#item-%d">Target link %03d</a> `, i, i)
	}
	html.WriteString("</nav></main></body></html>")
	url := "data:text/html;base64," + base64.StdEncoding.EncodeToString([]byte(html.String()))
	if err := tab.Navigate(ctx, url); err != nil {
		t.Fatalf("Navigate: %v", err)
	}

	m := NewZeroDOMMapper("")
	view, err := m.Look(ctx, tab)
	if err != nil {
		t.Fatalf("Look: %v", err)
	}
	const target = "Target link 119"
	foundTarget, foundHistory := false, false
	for _, el := range view.Targets {
		if el.Role != "link" {
			continue
		}
		switch el.Name {
		case target:
			foundTarget = true
		case "View history":
			foundHistory = true
		}
	}
	if !foundTarget {
		t.Fatalf("Look targets omitted %q from a 120-link sibling list (targets=%d)", target, len(view.Targets))
	}
	if !foundHistory {
		t.Fatal("Look target list omitted the visible link label View history")
	}

	deep, err := tab.DeepScan(ctx)
	if err != nil {
		t.Fatalf("DeepScan: %v", err)
	}
	foundTarget, foundHistory = false, false
	for _, el := range deep {
		if el.Role != "link" {
			continue
		}
		switch el.Name {
		case target:
			foundTarget = true
		case "View history":
			foundHistory = true
		}
	}
	if !foundTarget {
		t.Fatalf("DeepScan omitted %q from a 120-link page (elements=%d)", target, len(deep))
	}
	if !foundHistory {
		t.Fatal("DeepScan preferred the tooltip over the visible View history label")
	}
	matches, err := m.Find(ctx, tab, "View history", "text")
	if err != nil || len(matches) != 1 {
		t.Fatalf("Find(View history) = %d matches, err=%v; want the unique visible link", len(matches), err)
	}
}

func TestLiveReadScopesFragmentToSection(t *testing.T) {
	endpoint := contracts.Env("LIVE_CDP")
	if endpoint == "" {
		t.Skip("set OPENWEBHANDS_LIVE_CDP to run the fragment-read regression")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	b := browser.NewCDPBrowser(endpoint)
	if err := b.Launch(ctx, contracts.LaunchConfig{Mode: "attach"}); err != nil {
		t.Fatalf("Launch: %v", err)
	}
	tab, err := b.NewTab(ctx)
	if err != nil {
		t.Fatalf("NewTab: %v", err)
	}
	defer tab.Close(context.Background())

	page := `<!doctype html><html><body><nav>` +
		strings.Repeat("Navigation noise should not displace the requested section. ", 400) +
		`</nav><main><section id="target"><h2>Requested sequence section</h2>` +
		`<p>Fragment section marker: Common Sequence Operations and Mutable Sequence Methods.</p>` +
		`</section></main></body></html>`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprint(w, page)
	}))
	defer server.Close()
	url := server.URL + "/page#target"
	if err := tab.Navigate(ctx, url); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	targetText, err := tab.Eval(ctx, `() => document.querySelector("#target") ? document.querySelector("#target").innerText : ""`)
	if err != nil || !strings.Contains(targetText, "Fragment section marker") {
		t.Fatalf("target section not present in fixture: text=%q err=%v", targetText, err)
	}
	fragment, ok := fragmentSection(ctx, tab.(*browser.CDPTab))
	if !ok || !strings.Contains(fragment, "Fragment section marker") {
		t.Fatalf("fragment section extraction failed: ok=%v text=%q", ok, fragment)
	}
	content, err := NewZeroDOMMapper("").Read(ctx, tab, contracts.ReadOptions{MaxChars: 2000})
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !strings.Contains(content.Text, "Fragment section marker") {
		t.Fatalf("anchored read omitted target section: %q", content.Text)
	}
	if strings.Contains(content.Text, "Navigation noise") {
		t.Fatalf("anchored read returned the full page instead of the target section: %q", content.Text)
	}
}

func TestLiveArxivReadIncludesRenderedAuthor(t *testing.T) {
	endpoint := contracts.Env("LIVE_CDP")
	if endpoint == "" {
		t.Skip("set OPENWEBHANDS_LIVE_CDP to run the live read regression")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	b := browser.NewCDPBrowser(endpoint)
	if err := b.Launch(ctx, contracts.LaunchConfig{Mode: "attach"}); err != nil {
		t.Fatalf("Launch: %v", err)
	}
	tab, err := b.NewTab(ctx)
	if err != nil {
		t.Fatalf("NewTab: %v", err)
	}
	defer tab.Close(context.Background())
	if err := tab.Navigate(ctx, "https://arxiv.org/abs/1706.03762"); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	if err := tab.WaitFor(ctx, "document.body && document.body.innerText.includes('Vaswani')", 30*time.Second); err != nil {
		t.Fatalf("wait for rendered paper authors: %v", err)
	}
	content, err := NewZeroDOMMapper("").Read(ctx, tab, contracts.ReadOptions{MaxChars: 16000})
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !strings.Contains(content.Text, "Vaswani") {
		cdpTab := tab.(*browser.CDPTab)
		body, bodyErr := cdpTab.Eval(ctx, "() => document.body ? document.body.innerText : ''")
		md, mdOK := nativeMarkdown(ctx, cdpTab)
		t.Fatalf("Read omitted visible author; body has author=%v (len=%d, err=%v), native markdown ok=%v len=%d",
			strings.Contains(body, "Vaswani"), len(body), bodyErr, mdOK, len(md))
	}
}

func TestLiveMDNCompatibilityClickFitsControllerBudget(t *testing.T) {
	endpoint := contracts.Env("LIVE_CDP")
	if endpoint == "" {
		t.Skip("set OPENWEBHANDS_LIVE_CDP to run the live click regression")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	b := browser.NewCDPBrowser(endpoint)
	if err := b.Launch(ctx, contracts.LaunchConfig{Mode: "attach"}); err != nil {
		t.Fatalf("Launch: %v", err)
	}
	tab, err := b.NewTab(ctx)
	if err != nil {
		t.Fatalf("NewTab: %v", err)
	}
	defer tab.Close(context.Background())
	url := "https://developer.mozilla.org/en-US/docs/Web/API/AbortController/abort"
	if err := tab.Navigate(ctx, url); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	if err := tab.WaitFor(ctx, "document.body && document.body.innerText.includes('Browser compatibility')", 30*time.Second); err != nil {
		t.Fatalf("wait for compatibility link: %v", err)
	}
	m := NewZeroDOMMapper("")
	view, err := m.Look(ctx, tab)
	if err != nil {
		t.Fatalf("Look: %v", err)
	}
	var handle string
	for _, el := range view.Targets {
		if el.Role == "link" && el.Name == "Browser compatibility" {
			handle = el.Handle
			break
		}
	}
	if handle == "" {
		t.Fatal("native target list omitted Browser compatibility")
	}
	if _, err := tab.(*browser.CDPTab).PageChanged(ctx); err != nil {
		t.Fatalf("prime PageChanged: %v", err)
	}
	start := time.Now()
	res, err := dispatcher.New(m.HandleMap, m).Click(ctx, tab, handle)
	if err != nil || !res.OK {
		t.Fatalf("Click returned after %s: result=%+v err=%v", time.Since(start), res, err)
	}
	if elapsed := time.Since(start); elapsed >= 45*time.Second {
		t.Fatalf("Click took %s, at or beyond the controller deadline", elapsed)
	}
	finalURL, err := tab.URL(ctx)
	if err != nil || !strings.Contains(finalURL, "#browser_compatibility") {
		t.Fatalf("final URL = %q, err=%v; expected the compatibility anchor", finalURL, err)
	}
}

func TestLiveMDNReadIncludesLaterHeading(t *testing.T) {
	endpoint := contracts.Env("LIVE_CDP")
	if endpoint == "" {
		t.Skip("set OPENWEBHANDS_LIVE_CDP to run the live MDN read regression")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	b := browser.NewCDPBrowser(endpoint)
	if err := b.Launch(ctx, contracts.LaunchConfig{Mode: "attach"}); err != nil {
		t.Fatalf("Launch: %v", err)
	}
	tab, err := b.NewTab(ctx)
	if err != nil {
		t.Fatalf("NewTab: %v", err)
	}
	defer tab.Close(context.Background())
	url := "https://developer.mozilla.org/en-US/docs/Web/API/Document/querySelectorAll"
	if err := tab.Navigate(ctx, url); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	const heading = "Obtaining a list of matches"
	cdpTab := tab.(*browser.CDPTab)
	content, err := NewZeroDOMMapper("").Read(ctx, tab, contracts.ReadOptions{MaxChars: 9000})
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !strings.Contains(content.Text, heading) {
		body, bodyErr := cdpTab.Eval(ctx, "() => document.body ? document.body.innerText : ''")
		md, mdOK := nativeMarkdown(ctx, cdpTab)
		readyState, _ := cdpTab.Eval(ctx, "() => document.readyState")
		t.Fatalf("Read omitted rendered heading %q; readyState=%q, body has it=%v (len=%d, err=%v), native Markdown available=%v has it=%v (len=%d), Read chars=%d",
			heading, readyState, strings.Contains(body, heading), len(body), bodyErr, mdOK, strings.Contains(md, heading), len(md), len(content.Text))
	}
}
