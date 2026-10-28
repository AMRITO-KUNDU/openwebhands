package mapper

import (
	"context"
	"testing"
	"time"

	"openwebhands/contracts"
	browser "openwebhands/plugins/browser-cdp"
)

func TestLiveFragmentAnchorAncestryDebug(t *testing.T) {
	endpoint := contracts.Env("LIVE_CDP")
	if endpoint == "" {
		t.Skip("set OPENWEBHANDS_LIVE_CDP")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	b := browser.NewCDPBrowser(endpoint)
	if err := b.Launch(ctx, contracts.LaunchConfig{Mode: "attach"}); err != nil {
		t.Fatal(err)
	}
	tab, err := b.NewTab(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tab.Close(context.Background())
	urls := []string{
		"https://www.rfc-editor.org/rfc/rfc3986.html#section-1.1.1",
		"https://www.debian.org/doc/manuals/debian-reference/ch02.en.html#_basic_package_management_operations_with_the_commandline",
	}
	js := `() => {
		const t = document.querySelector(":target");
		if (!t) return JSON.stringify({error: "no :target", hash: location.hash});
		const txt = e => (e.innerText || e.textContent || "").trim();
		const chain = [];
		for (let e = t; e && chain.length < 9; e = e.parentElement) {
			chain.push({tag:e.tagName,id:e.id,cls:typeof e.className === "string" ? e.className : "",len:txt(e).length,head:txt(e).slice(0,100)});
		}
		const hs = Array.from(document.querySelectorAll("h1,h2,h3,h4,h5,h6"));
		const nearest = t.closest("h1,h2,h3,h4,h5,h6");
		return JSON.stringify({hash:location.hash,target:{tag:t.tagName,id:t.id,cls:typeof t.className === "string" ? t.className : "",outer:t.outerHTML.slice(0,300)},chain,nearest:nearest && {tag:nearest.tagName,text:txt(nearest)},headings:hs.slice(0,20).map(h=>({tag:h.tagName,id:h.id,text:txt(h).slice(0,100)}))});
	}`
	for _, url := range urls {
		if err := tab.Navigate(ctx, url); err != nil {
			t.Logf("navigate %s: %v", url, err)
			continue
		}
		cdp := tab.(*browser.CDPTab)
		_ = cdp.WaitLoad(ctx, 5*time.Second)
		info, err := cdp.Eval(ctx, js)
		section, ok := fragmentSection(ctx, cdp)
		t.Logf("URL=%s diag=%s fragmentOk=%v fragmentLen=%d preview=%q err=%v", url, info, ok, len(section), section[:min(len(section), 200)], err)
	}
}
