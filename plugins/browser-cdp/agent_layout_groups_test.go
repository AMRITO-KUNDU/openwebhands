package browser

import (
	"context"
	"encoding/base64"
	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"strings"
	"testing"
	"time"
)

func TestFixtureLookAndClickRepeatedLayoutAndAuthoredGroups(t *testing.T) {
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
	page := `<!doctype html><main>
 <style>.grid{display:flex}.card{width:180px;border:1px solid #444;padding:8px}.native{display:block}</style>
 <div class="grid">
 <div class="card"><a href="#alpha">Alpha camera</a><div>$99</div><div>Only 2 left</div><a href="#alpha">Details</a><button>Inspect</button></div>
 <div class="card"><a href="#beta">Beta camera</a><div>$49</div><div>In stock</div><ul><li>Two year warranty</li><li>Lightweight</li></ul><a href="#beta">Details</a><button onclick="window.result='beta'">Inspect</button></div>
 <div class="card"><a href="#gamma">Gamma camera</a><div>$79</div><div>Ships tomorrow</div><a href="#gamma">Details</a><button>Inspect</button></div>
 </div>
 <div role="group" class="native"><a href="#native">Native group item</a><div>$1</div><button>Buy</button></div>
 <div style="visibility:hidden"><a href="#hidden">Hidden item</a><div>$2</div></div>
 </main>`
	if err := tab.Navigate(ctx, "data:text/html;base64,"+base64.StdEncoding.EncodeToString([]byte(page))); err != nil {
		t.Fatal(err)
	}
	_ = tab.WaitLoad(ctx, 10*time.Second)
	snap, err := tab.AgentSnapshot(ctx, true)
	if err != nil {
		t.Fatal(err)
	}
	groups := 0
	current := ""
	beta := ""
	prices := map[string]string{}
	authored := false
	for _, n := range snap.Tree {
		if n.Role == "group" && n.Name == "Repeated item (layout)" {
			groups++
			current = ""
			if n.ID != "" {
				t.Fatal("synthetic group has reference")
			}
		}
		if n.Role == "group" && n.Name == "" {
			authored = true
			current = ""
		}
		if n.Role == "link" && strings.HasSuffix(n.Name, "camera") {
			current = n.Name
		}
		if n.Role == "text" && strings.HasPrefix(n.Name, "$") && current != "" {
			prices[current] = n.Name
		}
		if n.Role == "button" && n.Name == "Inspect" && current == "Beta camera" {
			beta = n.Selector
		}
		if n.Name == "Hidden item" {
			t.Fatal("hidden link exposed")
		}
	}
	if groups != 3 || !authored || prices["Alpha camera"] != "$99" || prices["Beta camera"] != "$49" || prices["Gamma camera"] != "$79" || beta == "" {
		t.Fatalf("unexpected grouping %d %v %+v", groups, authored, snap.Tree)
	}
	if err := tab.Act(ctx, beta, func(el contracts.Actable) error { return el.Click(ctx) }); err != nil {
		t.Fatal(err)
	}
	if got, err := tab.Eval(ctx, "window.result"); err != nil || !strings.Contains(got, "beta") {
		t.Fatalf("wrong target %s %v", got, err)
	}
	if _, err := tab.Eval(ctx, `document.querySelectorAll('.card')[1].querySelector('a').textContent='Different camera'`); err != nil {
		t.Fatal(err)
	}
	if err := tab.Act(ctx, beta, func(el contracts.Actable) error { return el.Click(ctx) }); err == nil {
		t.Fatal("recycled card reference was not rejected")
	}
}
