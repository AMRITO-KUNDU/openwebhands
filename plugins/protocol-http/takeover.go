package mcphttp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"openwebhands/contracts"
)

type takeoverTarget struct {
	Handle string   `json:"handle"`
	Role   string   `json:"role"`
	Name   string   `json:"name"`
	State  []string `json:"state,omitempty"`
}

type takeoverActionRequest struct {
	Action string `json:"action"`
	Target string `json:"target"`
	Value  string `json:"value,omitempty"`
}

func takeoverOwner(ctx context.Context) (tenant, owner string) {
	tenant = contracts.ClientID(ctx)
	if tenant != "" {
		owner = contracts.TenantWorkspaceKey(tenant)
	}
	return tenant, owner
}

func (h *Protocol) takeoverWorkspace(owner string) (contracts.Workspace, error) {
	if owner == "" {
		return nil, contracts.ErrControlOwnerRequired
	}
	if h.deps.Workspaces == nil {
		return nil, fmt.Errorf("tenant workspace pool is unavailable")
	}
	ws, err := h.deps.Workspaces.For(owner)
	if err != nil || ws == nil || ws.Tab() == nil || ws.Mapper() == nil || ws.Dispatcher() == nil {
		return nil, fmt.Errorf("tenant workspace is unavailable")
	}
	return ws, nil
}

func (h *Protocol) handleTakeoverPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	tenant, _ := takeoverOwner(r.Context())
	if tenant == "" {
		http.Error(w, "authenticated tenant required", http.StatusForbidden)
		return
	}
	q := ""
	if token := r.URL.Query().Get("token"); token != "" {
		q = "?token=" + url.QueryEscape(token)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	fmt.Fprintf(w, `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="referrer" content="no-referrer"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Browser takeover</title>
<style>
 body{font:15px system-ui;margin:0;background:#0d1117;color:#e6edf3}header{padding:14px 20px;border-bottom:1px solid #30363d;display:flex;gap:12px;align-items:center;flex-wrap:wrap}h1{font-size:17px;margin:0}button{border:1px solid #484f58;border-radius:6px;padding:8px 12px;background:#21262d;color:#e6edf3;cursor:pointer}button:disabled{opacity:.5;cursor:not-allowed}.start{background:#6e2b2b}.end{background:#1f5e3b}main{display:grid;grid-template-columns:minmax(320px,1.2fr) minmax(320px,1fr);gap:18px;padding:18px}.pane{min-width:0}.screen{width:100%%;border:1px solid #30363d;border-radius:8px;background:#161b22}.target{border:1px solid #30363d;border-radius:7px;padding:10px;margin:8px 0;background:#161b22}.target strong{display:block}.target small{color:#8b949e}.row{display:flex;gap:7px;margin-top:8px;flex-wrap:wrap}.value{min-width:120px;flex:1;padding:7px;border:1px solid #484f58;border-radius:5px;background:#0d1117;color:#e6edf3}.status{color:#8b949e}#message{min-height:24px;color:#d29922}.note{color:#8b949e;font-size:13px;margin:8px 20px 18px}@media(max-width:850px){main{grid-template-columns:1fr}}
</style></head><body>
<header><h1>Human browser takeover</h1><span id="status" class="status">Loading…</span><button id="start" class="start">Pause and take over</button><button id="end" class="end">Resume automation</button><button id="refresh">Refresh controls</button></header>
<main><section class="pane"><p>Live view of this tenant's browser session</p><img class="screen" src="/live%s" alt="Live browser page"></section><section class="pane"><p id="message"></p><div id="targets"></div></section></main>
<p class="note">Controls act on accessible page elements in this same tenant workspace. Agent calls are blocked while paused. This first version does not operate canvas-only or unnamed controls. The pause expires after 15 minutes. A token in a URL is sensitive; do not share this page link.</p>
<script>
const Q=location.search;const token=new URLSearchParams(Q).get('token');const $=id=>document.getElementById(id);
async function post(path,data){const r=await fetch(path,{method:'POST',headers:{'Authorization':'Bearer '+(token||''),'Content-Type':'application/json'},body:JSON.stringify(data||{})});let j={};try{j=await r.json()}catch(e){}if(!r.ok)throw new Error(j.error||('request failed ('+r.status+')'));return j}
async function refresh(){try{const r=await fetch('/takeover/state'+Q,{cache:'no-store'});const j=await r.json();if(!r.ok)throw new Error(j.error||'page state unavailable');$('status').textContent=j.paused?'Paused — human controls active':'Not paused — agent calls are enabled';render(j.targets||[]);$('message').textContent='';}catch(e){$('message').textContent=e.message}}
function button(label,fn){const b=document.createElement('button');b.textContent=label;b.onclick=fn;return b}
function render(targets){const root=$('targets');root.replaceChildren();if(!targets.length){root.textContent='No named interactive controls found. Refresh after the page changes.';return}for(const t of targets){const box=document.createElement('div');box.className='target';const title=document.createElement('strong');title.textContent=(t.name||'(unnamed)')+' — '+t.role;box.appendChild(title);if(t.state&&t.state.length){const state=document.createElement('small');state.textContent=t.state.join(', ');box.appendChild(state)}const actions=document.createElement('div');actions.className='row';actions.appendChild(button('Click',()=>act('click',t.handle,'')));if(['textbox','searchbox','spinbutton','slider','textfield'].includes(t.role)){const input=document.createElement('input');input.className='value';input.placeholder='Text to fill';input.autocomplete='off';actions.appendChild(input);actions.appendChild(button('Fill',()=>act('fill',t.handle,input.value)))}if(['combobox','listbox'].includes(t.role)){const input=document.createElement('input');input.className='value';input.placeholder='Visible option';actions.appendChild(input);actions.appendChild(button('Select',()=>act('select',t.handle,input.value)))}if(['checkbox','radio','switch'].includes(t.role)){const checked=(t.state||[]).includes('checked');actions.appendChild(button(checked?'Uncheck':'Check',()=>act(checked?'uncheck':'check',t.handle,'')))}box.appendChild(actions);root.appendChild(box)}}
async function act(action,target,value){try{await post('/takeover/action',{action,target,value});$('message').textContent='Action sent. Review the page, then refresh controls.';await refresh()}catch(e){$('message').textContent=e.message}}
$('start').onclick=async()=>{try{await post('/takeover/start');await refresh()}catch(e){$('message').textContent=e.message}};
$('end').onclick=async()=>{try{await post('/takeover/end');await refresh()}catch(e){$('message').textContent=e.message}};
$('refresh').onclick=refresh;refresh();
</script></body></html>`, q)
}

func (h *Protocol) handleTakeoverState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	tenant, owner := takeoverOwner(r.Context())
	if tenant == "" {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": "authenticated tenant required"})
		return
	}
	if !contracts.BrowserPaused(owner) {
		writeJSON(w, http.StatusOK, map[string]any{"paused": false, "targets": []takeoverTarget{}})
		return
	}
	release, err := contracts.BeginTakeoverAction(owner)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error()})
		return
	}
	defer release()
	ws, err := h.takeoverWorkspace(owner)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "tenant workspace unavailable"})
		return
	}
	view, err := ws.Mapper().Look(r.Context(), ws.Tab())
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "page state unavailable"})
		return
	}
	targets := make([]takeoverTarget, 0, len(view.Targets))
	for _, target := range view.Targets {
		targets = append(targets, takeoverTarget{Handle: target.Handle, Role: target.Role, Name: target.Name, State: append([]string(nil), target.State...)})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"paused":  contracts.BrowserPaused(owner),
		"url":     view.URL,
		"title":   view.Title,
		"targets": targets,
	})
}

func (h *Protocol) handleTakeoverStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	_, owner := takeoverOwner(r.Context())
	if err := contracts.PauseBrowser(owner); err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"paused": true})
}

func (h *Protocol) handleTakeoverEnd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	_, owner := takeoverOwner(r.Context())
	if err := contracts.ResumeBrowser(owner); err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"paused": false})
}

func (h *Protocol) handleTakeoverAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	tenant, owner := takeoverOwner(r.Context())
	if tenant == "" {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": "authenticated tenant required"})
		return
	}
	body := http.MaxBytesReader(w, r.Body, 8192)
	defer body.Close()
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	var input takeoverActionRequest
	if err := dec.Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid action request"})
		return
	}
	if strings.TrimSpace(input.Target) == "" || len(input.Target) > 256 || len(input.Value) > 4096 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "target or value is outside its size limit"})
		return
	}
	input.Action = strings.ToLower(strings.TrimSpace(input.Action))
	if input.Action != "click" && input.Action != "fill" && input.Action != "select" && input.Action != "check" && input.Action != "uncheck" && input.Action != "submit" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "unsupported human action"})
		return
	}
	if (input.Action == "fill" || input.Action == "select") && input.Value == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "this action requires a value"})
		return
	}
	release, err := contracts.BeginTakeoverAction(owner)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error()})
		return
	}
	defer release()
	ws, err := h.takeoverWorkspace(owner)
	if err != nil {
		release()
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "tenant workspace unavailable"})
		return
	}
	handle, err := resolveTakeoverTarget(r.Context(), ws, input.Target)
	if err != nil {
		release()
		writeJSON(w, http.StatusConflict, map[string]any{"error": "target is not unique or no longer available; refresh controls and choose a listed target"})
		return
	}
	var result contracts.ActionResult
	switch input.Action {
	case "click":
		result, err = ws.Dispatcher().Click(r.Context(), ws.Tab(), handle)
	case "fill":
		result, err = ws.Dispatcher().Fill(r.Context(), ws.Tab(), handle, input.Value)
	case "select":
		result, err = ws.Dispatcher().Select(r.Context(), ws.Tab(), handle, input.Value)
	case "check":
		result, err = ws.Dispatcher().Check(r.Context(), ws.Tab(), handle, true)
	case "uncheck":
		result, err = ws.Dispatcher().Check(r.Context(), ws.Tab(), handle, false)
	case "submit":
		result, err = ws.Dispatcher().Submit(r.Context(), ws.Tab(), handle)
	}
	if err != nil || !result.OK {
		release()
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "browser action was refused or failed; refresh controls before trying again"})
		return
	}
	if h.deps.Bus != nil {
		h.deps.Bus.Publish("action.after", contracts.Event{
			Topic: "action.after", Source: "protocol-http-takeover",
			Payload: map[string]any{"client": tenant, "action": "human_" + input.Action, "ok": true},
		})
	}
	release()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "action": input.Action})
}

func resolveTakeoverTarget(ctx context.Context, ws contracts.Workspace, target string) (string, error) {
	if _, ok := ws.Mapper().Locator(target); ok {
		return target, nil
	}
	matches, err := ws.Mapper().Resolve(ctx, ws.Tab(), target)
	if err != nil {
		return "", err
	}
	if len(matches) != 1 {
		return "", fmt.Errorf("target %q resolved to %d elements", target, len(matches))
	}
	return matches[0].Handle, nil
}
