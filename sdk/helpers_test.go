package openwebhands_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/AMRITO-KUNDU/openwebhands/sdk"
)

// The helpers every browser test shares. They live in one place so a test file
// holds only the behaviour it is named after.

// setPage replaces the body of the page under test, so a test states its own HTML
// instead of depending on a fixture another test might change.
func setPage(t *testing.T, page *openwebhands.Page, html string) {
	t.Helper()
	js := fmt.Sprintf(`(() => { document.body.innerHTML = %s; return "ok"; })()`, quote(html))
	if _, err := page.Evaluate(context.Background(), js); err != nil {
		t.Fatalf("write the test page: %v", err)
	}
}

// quote renders a Go string as a JSON literal, so a quote in the HTML cannot break
// out of the script.
func quote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// min is the smaller of two ints.
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
