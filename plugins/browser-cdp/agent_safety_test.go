package browser

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

func TestFixtureLookAndClickAgentReferenceSafety(t *testing.T) {
	if testing.Short() {
		t.Skip("browser fixture")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	b := launchForTest(t, ctx)
	tabI, err := b.NewTab(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tab := tabI.(*CDPTab)
	html := `<html><body>
 <section><article id="alpha"><h2>Alpha</h2><button onclick="window.last='Alpha'">Add</button></article>
 <article id="beta"><h2>Beta</h2><button onclick="window.last='Beta'">Add</button></article></section>
 <button id="disabled" disabled>Disabled</button>
 <button id="target" onclick="window.last='Wrong'">Target</button>
 <div id="shadow"></div><script>document.querySelector('#shadow').attachShadow({mode:'open'}).innerHTML='<button onclick="window.last=\'Shadow\'">Shadow</button>'</script>
 <iframe srcdoc="<button onclick=&quot;parent.postMessage('frame-hit','*')&quot;>Frame child</button>"></iframe>
 <script>window.addEventListener('message',e=>{if(e.data==='frame-hit')window.last='Frame'})</script>
 </body></html>`
	if err := tab.Navigate(ctx, "data:text/html;base64,"+base64.StdEncoding.EncodeToString([]byte(html))); err != nil {
		t.Fatal(err)
	}
	_ = tab.WaitLoad(ctx, 10*time.Second)
	eval := func(js string) string {
		t.Helper()
		v, e := tab.Eval(ctx, js)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	snap := func(scope string) contracts.Snapshot {
		t.Helper()
		v, e := tab.AgentSnapshotScoped(ctx, true, scope)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	find := func(s contracts.Snapshot, name string, n int) contracts.TreeNode {
		t.Helper()
		for _, node := range s.Tree {
			if node.Name == name && node.Role == "button" {
				n--
				if n == 0 {
					return node
				}
			}
		}
		t.Fatalf("button %q not found in %+v", name, s.Tree)
		return contracts.TreeNode{}
	}
	click := func(ref string) error {
		return tab.Act(ctx, ref, func(el contracts.Actable) error { return el.Click(ctx) })
	}
	all := snap("")
	beta := find(all, "Add", 2)
	scoped := snap("#beta")
	if got := find(scoped, "Add", 1); got.ID != beta.ID || got.Selector != beta.Selector {
		t.Fatalf("scoped ref changed: %+v != %+v", got, beta)
	}
	for _, n := range scoped.Tree {
		if n.Name == "Alpha" || n.Name == "Target" {
			t.Fatalf("scope leaked: %+v", scoped.Tree)
		}
	}
	if _, err := tab.AgentSnapshotScoped(ctx, true, "article"); err == nil {
		t.Fatal("ambiguous scope accepted")
	}
	eval("(document.querySelector('section').prepend(document.querySelector('#beta')), true)")
	reordered := snap("")
	if got := find(reordered, "Add", 1); got.ID != beta.ID {
		t.Fatalf("reorder changed ID: %s != %s", got.ID, beta.ID)
	}
	if err := click(beta.Selector); err != nil {
		t.Fatalf("click after reorder: %v", err)
	}
	if got := eval("window.last"); !strings.Contains(got, "Beta") {
		t.Fatalf("wrong click: %s", got)
	}
	eval("document.querySelector('#beta h2').textContent='Gamma'")
	if err := click(beta.Selector); err == nil || !strings.Contains(err.Error(), "stale") {
		t.Fatalf("context mutation not rejected: %v", err)
	}
	renamed := snap("")
	if got := find(renamed, "Add", 1); got.ID == beta.ID {
		t.Fatal("ref reused after context mutation")
	}
	fresh := find(renamed, "Add", 1)
	eval("(document.querySelector('#beta button').replaceWith(document.querySelector('#beta button').cloneNode(true)), true)")
	if err := click(fresh.Selector); err == nil {
		t.Fatal("replacement accepted")
	}
	after := snap("")
	disabled := find(after, "Disabled", 1)
	started := time.Now()
	if err := click(disabled.Selector); err == nil {
		t.Fatal("disabled clicked")
	}
	if elapsed := time.Since(started); elapsed > 3*time.Second {
		t.Fatalf("disabled refusal too slow: %s", elapsed)
	}
	target := find(after, "Target", 1)
	eval("(document.body.appendChild(Object.assign(document.createElement('div'),{id:'cover',style:'position:fixed;inset:0;z-index:9999;background:white'})),true)")
	started = time.Now()
	if err := click(target.Selector); err == nil {
		t.Fatal("covered click reported success")
	}
	if elapsed := time.Since(started); elapsed > 3*time.Second {
		t.Fatalf("covered refusal too slow: %s", elapsed)
	}
	if got := eval("window.last"); strings.Contains(got, "Wrong") {
		t.Fatal("covered button actually clicked")
	}
	eval("(document.querySelector('#cover').remove(),true)")
	after = snap("")
	if err := click(find(after, "Shadow", 1).Selector); err != nil {
		t.Fatalf("shadow click: %v", err)
	}
	if got := eval("window.last"); !strings.Contains(got, "Shadow") {
		t.Fatalf("shadow click not observed: %s", got)
	}
	if err := click(find(after, "Frame child", 1).Selector); err != nil {
		t.Fatalf("frame click: %v", err)
	}
	end := time.Now().Add(time.Second)
	for time.Now().Before(end) {
		if got := eval("window.last"); strings.Contains(got, "Frame") {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("frame action event not received")
}
