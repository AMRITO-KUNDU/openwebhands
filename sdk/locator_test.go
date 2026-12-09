package openwebhands_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocatorReadsAndMovesTheElement(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<div id="tall" style="height:2000px"></div>`+
		`<label><input type="checkbox" id="agree"> Agree</label>`+
		`<p id="rich">Hello <b>world</b></p>`)

	rich := page.Locator("#rich")
	if html, err := rich.InnerHTML(ctx); err != nil || !strings.Contains(html, "<b>world</b>") {
		t.Fatalf("innerHTML = %q, err = %v", html, err)
	}
	if text, err := rich.TextContent(ctx); err != nil || text != "Hello world" {
		t.Fatalf("textContent = %q, err = %v", text, err)
	}

	box := page.Locator("#agree")
	if checked, err := box.IsChecked(ctx); err != nil || checked {
		t.Fatalf("checked = %v, err = %v; want false", checked, err)
	}
	if err := box.Check(ctx, nil); err != nil {
		t.Fatalf("check: %v", err)
	}
	if checked, err := box.IsChecked(ctx); err != nil || !checked {
		t.Fatalf("checked = %v, err = %v; want true", checked, err)
	}

	if err := box.ScrollTo(ctx, nil); err != nil {
		t.Fatalf("scroll_to: %v", err)
	}
	if err := box.Highlight(ctx); err != nil {
		t.Fatalf("highlight: %v", err)
	}
	if got, _ := page.Evaluate(ctx, `document.querySelector("#agree").style.outline`); string(got) == "" {
		t.Fatalf("highlight did not set an outline")
	}
	centre, err := box.Centroid(ctx)
	if err != nil {
		t.Fatalf("centroid: %v", err)
	}
	if centre.X <= 0 || centre.Y <= 0 {
		t.Fatalf("centroid = %+v", centre)
	}
}

func TestSetInputFiles(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()

	dir := t.TempDir()
	path := filepath.Join(dir, "receipt.txt")
	if err := os.WriteFile(path, []byte("paid"), 0o600); err != nil {
		t.Fatalf("write the file: %v", err)
	}

	setPage(t, page, `<input type="file" id="upload" aria-label="Receipt">`)
	if err := page.Locator("#upload").SetInputFiles(ctx, []string{path}, nil); err != nil {
		t.Fatalf("set input files: %v", err)
	}
	got, err := page.Evaluate(ctx, `(() => { const f = document.querySelector("#upload").files; return f.length + ":" + (f[0] ? f[0].name : ""); })()`)
	if err != nil {
		t.Fatalf("read the input: %v", err)
	}
	if !strings.Contains(string(got), "1:receipt.txt") {
		t.Fatalf("files = %s; want 1:receipt.txt", got)
	}
}

func TestDragAndDropMovesWithRealMouseEvents(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	// Listeners are attached in the same evaluation that writes the markup: a
	// <script> tag inserted through innerHTML never executes.
	setup := `(() => {
		document.body.innerHTML = '<div id="src" style="width:80px;height:40px;background:#ccc">drag</div>' +
			'<div id="dst" style="width:200px;height:120px;background:#eee;margin-top:40px">drop</div>';
		window.__moves = 0; window.__pressed = false; window.__dropped = false;
		document.getElementById("src").addEventListener("mousedown", () => { window.__pressed = true; });
		document.addEventListener("mousemove", () => { window.__moves++; });
		document.getElementById("dst").addEventListener("mouseup", () => { window.__dropped = true; });
		return "ok";
	})()`
	if _, err := page.Evaluate(ctx, setup); err != nil {
		t.Fatalf("write the test page: %v", err)
	}

	if err := page.DragAndDrop(ctx, "#src", "#dst"); err != nil {
		t.Fatalf("drag and drop: %v", err)
	}
	if got, _ := page.Evaluate(ctx, "window.__pressed === true"); string(got) != "true" {
		t.Fatal("the source never received a mousedown")
	}
	if got, _ := page.Evaluate(ctx, "window.__moves"); string(got) == "0" {
		t.Fatal("the mouse never moved between press and release")
	}
	if got, _ := page.Evaluate(ctx, "window.__dropped === true"); string(got) != "true" {
		t.Fatal("the target never received the release")
	}
}
