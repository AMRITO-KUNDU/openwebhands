# Embed OpenWebHands with Go

The embeddable Go client is the `openwebhands/sdk` module. It uses sibling modules in this repository’s Go workspace, so use it from the checked-out workspace; it is not currently published as a standalone `go get` dependency.

## Run the example

The example connects to Chrome or Chromium over the Chrome DevTools Protocol (CDP). By default it uses `ws://127.0.0.1:9222`; set `CDP_URL` if your browser listens elsewhere. Start Chrome or Chromium with remote debugging enabled before running the example.

From the repository root:

```bash
go run ./sdk/examples/minimal
```

You can pass a page URL as an optional argument:

```bash
go run ./sdk/examples/minimal https://example.com
```

The [example source](../sdk/examples/minimal/main.go) shows context timeouts, error handling, navigation, and a structured page map.

## Embed it in the repository workspace

Import the SDK package (not the internal `openwebhands/contracts` module):

```go
import openwebhands "openwebhands/sdk"

client, err := openwebhands.New(ctx, openwebhands.Config{})
if err != nil {
    return err
}
defer client.Close()

if _, err := client.Navigate(ctx, "https://example.com"); err != nil {
    return err
}
page, err := client.Map(ctx)
if err != nil {
    return err
}
fmt.Println(page.Title, len(page.Elements))
```

The zero-value config attaches to the default CDP endpoint. Set `CDPURL` to override it, or use `Mode: "launch"` to let OpenWebHands start its own browser. See [`sdk/client.go`](../sdk/client.go) for the full exported API and [deployment guidance](DEPLOYMENT.md) for browser and security configuration.
