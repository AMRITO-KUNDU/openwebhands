package browser

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

func TestFixtureLookAndClickPointerEvidence(t *testing.T) {
	if testing.Short() {
		t.Skip("browser fixture")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	b := launchForTest(t, ctx)
	ti, err := b.NewTab(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tab := ti.(*CDPTab)
	html := `<!doctype html><main>
 <style>.ptr{cursor:pointer;padding:10px;display:inline-block;border:1px solid}.choice{display:inline-block;position:relative}.choice input{position:absolute;opacity:0;width:40px;height:30px}.choice label{position:relative;display:inline-block;cursor:pointer;background:#abc;padding:10px}.choice input:disabled+label{pointer-events:none}.cover-wrapper{display:inline-block;position:relative}#overlay{position:absolute;inset:0;background:black;z-index:9}</style>
 <article><h2>Alpha</h2><div class="ptr" onclick="window.receipt='alpha'"><span>Add</span></div></article>
 <article><h2>Beta</h2><div id="beta" class="ptr" onclick="window.receipt='beta'"><span>Add</span></div></article>
 <div id="candidate" class="ptr" onclick="window.receipt='changed'">Inspect</div>
 <div class="ptr">Looks clickable but not</div>
 <div class="ptr" onclick="window.receipt='hidden'" style="opacity:0">Invisible</div>
 <div aria-disabled="true"><div class="ptr" onclick="window.receipt='disabled'">Disabled custom</div></div>
 <div role="dialog" hidden><div class="ptr" onclick="window.receipt='closed'">Closed</div></div>
 <div class="cover-wrapper"><div id="covered" class="ptr" onclick="window.receipt='covered'">Covered</div><div id="overlay"></div></div>
 <div role="group" aria-label="Colour">
 <div class="choice"><input type="radio" id="blue" name="colour"><label for="blue">Blue</label></div>
 <div class="choice"><input type="radio" id="black" name="colour" checked><label for="black">Black</label></div>
 <div class="choice"><input type="radio" id="red" name="colour" disabled><label for="red">Red</label></div>
 <input type="radio" id="unlabelled" aria-label="Hidden with no visible label" style="opacity:0">
 <div class="choice"><input type="radio" id="ambiguous" aria-label="Ambiguous visual label"><label for="ambiguous">First label</label><label for="ambiguous">Second label</label></div>
 </div></main>`
	if err := tab.Navigate(ctx, "data:text/html;base64,"+base64.StdEncoding.EncodeToString([]byte(html))); err != nil {
		t.Fatal(err)
	}
	_ = tab.WaitLoad(ctx, 10*time.Second)
	snap, err := tab.AgentSnapshot(ctx, true)
	if err != nil {
		t.Fatal(err)
	}
	var beta, inspect, blue, covered, black string
	add := 0
	redDisabled := false
	for _, n := range snap.Tree {
		if n.Name == "Add" && n.Role == "clickable" {
			add++
			if strings.Contains(n.Hint, "Beta") {
				beta = n.Selector
			}
		}
		if n.Name == "Inspect" && n.Role == "clickable" {
			inspect = n.Selector
		}
		if n.Name == "Blue" && n.Role == "clickable" {
			blue = n.Selector
		}
		if n.Name == "Black" && n.Role == "clickable" && n.Checked {
			black = n.Selector
		}
		if n.Name == "Red" && n.Role == "radio" && n.Disabled && n.ID == "" {
			redDisabled = true
		}
		if n.Name == "Covered" && n.Role == "clickable" {
			covered = n.Selector
		}
		if n.ID != "" && (n.Name == "Invisible" || n.Name == "Closed" || n.Name == "Disabled custom" || n.Name == "Looks clickable but not" || n.Name == "Hidden with no visible label" || n.Name == "Ambiguous visual label") {
			t.Fatalf("phantom reference: %+v", n)
		}
	}
	if add != 2 || beta == "" || inspect == "" || blue == "" || black == "" || covered == "" || !redDisabled {
		t.Fatalf("missing evidence add=%d red=%v tree=%+v", add, redDisabled, snap.Tree)
	}
	click := func(ref string) error {
		return tab.Act(ctx, ref, func(el contracts.Actable) error { return el.Click(ctx) })
	}
	if err := click(beta); err != nil {
		t.Fatal(err)
	}
	if got, e := tab.Eval(ctx, "window.receipt"); e != nil || !strings.Contains(got, "beta") {
		t.Fatalf("wrong target %s %v", got, e)
	}
	if _, e := tab.Eval(ctx, `document.querySelector('#candidate').textContent='Different'`); e != nil {
		t.Fatal(e)
	}
	if e := click(inspect); e == nil {
		t.Fatal("changed visible label accepted stale ref")
	}
	if e := click(covered); e == nil {
		t.Fatal("covered pointer accepted")
	}
	if e := click(blue); e != nil {
		t.Fatal(e)
	}
	if got, e := tab.Eval(ctx, `document.querySelector('#blue').checked`); e != nil || !strings.Contains(got, "true") {
		t.Fatalf("native radio did not change %s %v", got, e)
	}
	if _, e := tab.Eval(ctx, `document.querySelector('#black').disabled=true`); e != nil {
		t.Fatal(e)
	}
	if e := click(black); e == nil {
		t.Fatal("disabled associated input accepted stale ref")
	}
}
