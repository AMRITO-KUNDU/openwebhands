// lookup prints what an agent is handed before it decides what to click.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/AMRITO-KUNDU/openwebhands/sdk"
)

func main() {
	url := os.Args[1]
	ctx := context.Background()

	browser, err := openwebhands.LaunchLocalBrowser(ctx, &openwebhands.LocalBrowserLaunchOptions{Headless: true})
	if err != nil {
		panic(err)
	}
	defer browser.Close(ctx)
	client, err := openwebhands.Create(ctx, openwebhands.CreateOptions{Browser: browser})
	if err != nil {
		panic(err)
	}
	defer client.Close(ctx)

	bctx, _ := browser.Context()
	pages, _ := bctx.Pages(ctx)
	page := pages[0]
	if _, err := page.Goto(ctx, url, nil); err != nil {
		panic(err)
	}

	tree, err := page.Snapshot(ctx, nil)
	if err != nil {
		panic(err)
	}
	observed, err := client.Observe(ctx, nil, nil)
	if err != nil {
		panic(err)
	}
	actions, _ := json.Marshal(observed.Data)

	out := map[string]any{
		"snapshotChars": len(tree.FormattedTree),
		"observeChars":  len(actions),
		"actions":       len(observed.Data),
		"snapshot":      tree.FormattedTree,
		"observe":       string(actions),
	}
	enc, _ := json.MarshalIndent(out, "", " ")
	fmt.Println(string(enc))
}
