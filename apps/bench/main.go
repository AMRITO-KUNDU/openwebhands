// Benchmark: the same steps as the reference SDK's local path, timed.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/sdk"
)

type contact struct {
	Email string `json:"email"`
}

type marks struct {
	FirstPage float64 `json:"firstPage"` // launch -> page loaded, the cold start that matters
	Launch    float64 `json:"launch"`
	Create    float64 `json:"create"`
	Pages     float64 `json:"pages"`
	Goto      float64 `json:"goto"`
	Snapshot  float64 `json:"snapshot"`
	Click     float64 `json:"click"`
	Eval      float64 `json:"evaluate"`
	Observe   float64 `json:"observe"`
	Act       float64 `json:"act"`
	Extract   float64 `json:"extract"`
	BigSnap   float64 `json:"bigSnapshot"`
	Close     float64 `json:"close"`
	SnapChars int     `json:"snapshotChars"`
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

func run(ctx context.Context, url string) (marks, error) {
	var m marks
	var t time.Time
	start := time.Now()

	t = time.Now()
	browser, err := openwebhands.LaunchLocalBrowser(ctx, &openwebhands.LocalBrowserLaunchOptions{Headless: true})
	if err != nil {
		return m, err
	}
	m.Launch = ms(time.Since(t))

	t = time.Now()
	client, err := openwebhands.Create(ctx, openwebhands.CreateOptions{Browser: browser})
	if err != nil {
		return m, err
	}
	m.Create = ms(time.Since(t))

	t = time.Now()
	bctx, err := browser.Context()
	if err != nil {
		return m, err
	}
	pages, err := bctx.Pages(ctx)
	if err != nil {
		return m, err
	}
	page := pages[0]
	m.Pages = ms(time.Since(t))

	// Launching is lazy: the browser comes up on first use. Force it here so the
	// launch cost is measured once, and not inside the goto below.
	if _, err := page.Title(ctx); err != nil {
		return m, err
	}

	t = time.Now()
	if _, err := page.Goto(ctx, url, nil); err != nil {
		return m, err
	}
	m.Goto = ms(time.Since(t))
	m.FirstPage = ms(time.Since(start))

	t = time.Now()
	tree, err := page.Snapshot(ctx, nil)
	if err != nil {
		return m, err
	}
	m.Snapshot = ms(time.Since(t))
	m.SnapChars = len(tree.FormattedTree)

	t = time.Now()
	if err := page.Locator("button").First().Click(ctx, nil); err != nil {
		return m, err
	}
	m.Click = ms(time.Since(t))

	t = time.Now()
	if _, err := page.Evaluate(ctx, "document.body.innerHTML.length"); err != nil {
		return m, err
	}
	m.Eval = ms(time.Since(t))

	// The three verbs a model-driven browser cannot do without a key.
	t = time.Now()
	if _, err := client.Observe(ctx, nil, nil); err != nil {
		return m, err
	}
	m.Observe = ms(time.Since(t))

	t = time.Now()
	if _, err := client.Act(ctx, openwebhands.ActInstruction("fill the email with bench@example.com"), nil); err != nil {
		return m, err
	}
	m.Act = ms(time.Since(t))

	t = time.Now()
	if _, err := openwebhands.Extract[contact](ctx, client, "the email that was entered", nil); err != nil {
		return m, err
	}
	m.Extract = ms(time.Since(t))

	// A page with 100 rows: what a snapshot costs when the page is not a toy.
	if big := os.Getenv("BENCH_BIG_PAGE"); big != "" {
		if _, err := page.Goto(ctx, "file://"+big, nil); err != nil {
			return m, err
		}
		t = time.Now()
		tree, err := page.Snapshot(ctx, nil)
		if err != nil {
			return m, err
		}
		m.BigSnap = ms(time.Since(t))
		m.SnapChars = len(tree.FormattedTree)
	}

	t = time.Now()
	_ = client.Close(ctx)
	_ = browser.Close(ctx)
	m.Close = ms(time.Since(t))
	return m, nil
}

func main() {
	url := os.Args[1]
	runs, _ := json.Marshal(map[string]any{"ok": true, "runs": nil})
	_ = runs
	var all []marks
	for i := 0; i < 3; i++ {
		m, err := run(context.Background(), url)
		if err != nil {
			out, _ := json.Marshal(map[string]any{"ok": false, "error": err.Error()})
			fmt.Println(string(out))
			return
		}
		all = append(all, m)
	}
	out, _ := json.Marshal(map[string]any{"ok": true, "runs": all})
	fmt.Println(string(out))
}
