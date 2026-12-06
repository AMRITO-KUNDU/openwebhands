package stagehand_test

import (
	"context"
	"strings"
	"testing"
)

// Code mode: one script for the work a sequence of clicks cannot express.
//
// The default stays small — click, fill, select, press and friends by id — and a
// script is the escape hatch for the rest. These tests say what the escape hatch
// can actually do.

func TestRunCodeReturnsTheScriptsValue(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<table><tbody>`+
		`<tr><td>Hosting</td><td>12</td></tr>`+
		`<tr><td>Domain</td><td>30</td></tr>`+
		`</tbody></table>`)

	result, err := page.RunCode(ctx, `
		const rows = await page.locator("tbody tr").count();
		let total = 0;
		for (let i = 0; i < rows; i++) {
			const cell = page.locator("tbody tr").nth(i).locator("td").nth(1);
			total += Number((await cell.textContent()).trim());
		}
		console.log("summed", rows, "rows");
		return { rows, total };
	`, nil)
	if err != nil {
		t.Fatalf("run code: %v", err)
	}
	value, ok := result.Value.(map[string]any)
	if !ok {
		t.Fatalf("value = %#v; want an object", result.Value)
	}
	if value["rows"] != float64(2) || value["total"] != float64(42) {
		t.Fatalf("value = %+v; want rows 2 total 42", value)
	}
	if len(result.Logs) == 0 || !strings.Contains(result.Logs[0], "summed 2 rows") {
		t.Fatalf("logs = %v; want the console line", result.Logs)
	}
}

func TestRunCodeCanClickAndFill(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<input id="email" aria-label="Email">`+
		`<button onclick="window.__sent = document.getElementById('email').value">Send</button>`)

	if _, err := page.RunCode(ctx, `
		await page.locator("#email").fill("hi@example.com");
		await page.locator("button").click();
		return document.getElementById("email").value;
	`, nil); err != nil {
		t.Fatalf("run code: %v", err)
	}
	if got, _ := page.Evaluate(ctx, "window.__sent || ''"); !strings.Contains(string(got), "hi@example.com") {
		t.Fatalf("the click did not see the filled value: %s", got)
	}
}

func TestRunCodeReportsAScriptError(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<p>nothing here</p>`)

	_, err := page.RunCode(ctx, `await page.locator("#missing").click(); return 1;`, nil)
	if err == nil {
		t.Fatal("a click on a missing element succeeded")
	}
	if !strings.Contains(err.Error(), "no element matches") {
		t.Fatalf("error = %v; want it to name the missing selector", err)
	}
}

// A navigation destroys the document the script is running in, so it is refused
// with a message that says what to do instead.
func TestRunCodeRefusesNavigation(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<p>here</p>`)

	_, err := page.RunCode(ctx, `await page.goto("https://example.com"); return 1;`, nil)
	if err == nil {
		t.Fatal("page.goto was allowed inside a script")
	}
	if !strings.Contains(err.Error(), "goto") {
		t.Fatalf("error = %v; want it to point at the goto tool", err)
	}
}

func TestRunCodeEmptyScriptIsRefused(t *testing.T) {
	_, page := live(t)
	if _, err := page.RunCode(context.Background(), "   ", nil); err == nil {
		t.Fatal("an empty script was accepted")
	}
}
