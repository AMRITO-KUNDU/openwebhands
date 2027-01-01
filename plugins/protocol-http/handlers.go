package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/sdk"
)

// The two failures the transport raises itself, so a handler can tell a caller's
// mistake from a browser's.
var (
	errBadRequest = errors.New("bad request")
	errNotFound   = errors.New("not found")
)

// The messages MCP gives, word for word. An agent that learned to recover from
// "call snapshot again" should not have to learn a second dialect because it
// reached the same tool over HTTP.
const (
	noHydratedSnapshotError = "No hydrated snapshot exists for the active page; call snapshot first."
	navigatedSnapshotError  = "The active page navigated after its snapshot; call snapshot again."
	staleSnapshotIDTemplate = `Snapshot ID "%s" is stale or not actionable; call snapshot again.`
)

// Handler returns the raw routes for embedding behind the caller's authentication middleware. Use Start for network serving.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("GET /version", s.handleVersion)

	mux.HandleFunc("GET /v1/sessions", s.handleListSessions)
	mux.HandleFunc("POST /v1/sessions", s.handleCreateSession)
	mux.HandleFunc("DELETE /v1/sessions/{name}", s.handleDeleteSession)

	mux.HandleFunc("POST /v1/goto", s.handleGoto)
	mux.HandleFunc("GET /v1/snapshot", s.handleSnapshot)
	mux.HandleFunc("GET /v1/page", s.handlePage)
	mux.HandleFunc("GET /v1/tabs", s.handleTabs)
	mux.HandleFunc("POST /v1/tabs", s.handleTabs)
	mux.HandleFunc("POST /v1/run", s.handleRun)
	mux.HandleFunc("POST /v1/verify", s.handleAgentVerify)
	mux.HandleFunc("POST /v1/extract", s.handleExtract)
	mux.HandleFunc("POST /v1/evaluate", s.handleEvaluate)
	mux.HandleFunc("GET /v1/text", s.handleText)
	mux.HandleFunc("POST /v1/inspect", s.handleAgentInspect)
	mux.HandleFunc("POST /v1/read", s.handleAgentRead)
	mux.HandleFunc("POST /v1/download", s.handleAgentDownload)
	mux.HandleFunc("POST /v1/drag", s.handleAgentDrag)
	mux.HandleFunc("GET /v1/screenshot", s.handleScreenshot)
	mux.HandleFunc("GET /v1/pdf", s.handlePDF)
	mux.HandleFunc("POST /v1/close", s.handleClose)
	if s.opts.CLIExtras {
		mux.HandleFunc("POST /_cli/advanced", s.handleAdvanced)
		mux.HandleFunc("POST /_cli/screenshot-delta", s.handleVisualDelta)
	}

	return mux
}

// ---- plumbing --------------------------------------------------------------

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(value)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, openwebhands.ErrNoMatch):
		// The page answered nothing. That is a fact about the page, not a fault in
		// the request, so it is reported as unprocessable rather than as a bad
		// request the caller could fix by rewording.
		status = http.StatusUnprocessableEntity
	case errors.Is(err, errBadRequest):
		status = http.StatusBadRequest
	case errors.Is(err, errNotFound):
		status = http.StatusNotFound
	}
	writeJSON(w, status, map[string]any{"error": err.Error(), "code": status})
}

// decode reads a JSON body, treating an empty one as an empty request rather than
// an error: `curl -X POST /v1/close` with no body has to work.
func decode(r *http.Request, destination any) error {
	if r.Body == nil {
		return nil
	}
	decoder := json.NewDecoder(io.LimitReader(r.Body, 4<<20))
	if err := decoder.Decode(destination); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return fmt.Errorf("%w: %v", errBadRequest, err)
	}
	return nil
}

// sessionFor resolves which browser a call means, creating the default one when
// the caller names nothing.
func (s *Server) sessionFor(r *http.Request, body string) (*session, error) {
	name := body
	if name == "" {
		name = r.URL.Query().Get("session")
	}
	return s.sessionContext(r.Context(), name, true)
}

// withTimeout bounds one call. A page that never settles must not hold a
// connection open until the client gives up.
func withTimeout(r *http.Request, fallback time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), fallback)
}

// ---- discovery -------------------------------------------------------------

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"product":         "openwebhands",
		"version":         openwebhands.Version,
		"api":             "v1",
		"docs":            "https://github.com/AMRITO-KUNDU/openwebhands/blob/main/docs/http-api.md",
		"default_session": DefaultSession,
		"endpoints": []map[string]string{
			{"method": "GET", "path": "/health", "what": "liveness, version, how many browsers are up"},
			{"method": "GET", "path": "/v1/sessions", "what": "list sessions and the pages open in each"},
			{"method": "POST", "path": "/v1/sessions", "what": `create one: {"name":"work"}`},
			{"method": "DELETE", "path": "/v1/sessions/{name}", "what": "close one session and its browser"},
			{"method": "POST", "path": "/v1/goto", "what": `navigate: {"url":"https://example.com"}`},
			{"method": "GET", "path": "/v1/snapshot", "what": "the page as a tree, one line per node, each with an id"},
			{"method": "POST", "path": "/v1/run", "what": `act: {"instruction":"click sign in"}, {"op":"click","id":"0-15"}, {"actions":[...]} or {"code":"..."}`},
			{"method": "POST", "path": "/v1/extract", "what": `typed data: {"fields":["total","invoice number"]}`},
			{"method": "POST", "path": "/v1/evaluate", "what": `run an expression: {"expression":"document.title"}`},
			{"method": "GET", "path": "/v1/text", "what": "the page's visible text"},
			{"method": "GET", "path": "/v1/screenshot", "what": "PNG of the viewport, or ?full_page=true"},
			{"method": "GET", "path": "/v1/pdf", "what": "the page as a PDF"},
			{"method": "POST", "path": "/v1/close", "what": `close a session: {"session":"default"}`},
		},
		"note": "Every call takes ?session=name. Naming none uses the default session, launched on first use.",
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	count := len(s.sessions)
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"status":   "ok",
		"product":  "openwebhands",
		"version":  openwebhands.Version,
		"sessions": count,
	})
}

func (s *Server) handleVersion(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"product": "openwebhands",
		"version": openwebhands.Version,
		"api":     "v1",
	})
}

// ---- sessions --------------------------------------------------------------

func (s *Server) handleListSessions(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := withTimeout(r, 30*time.Second)
	defer cancel()

	s.mu.Lock()
	list := make([]*session, 0, len(s.sessions))
	for _, item := range s.sessions {
		list = append(list, item)
	}
	s.mu.Unlock()

	out := make([]map[string]any, 0, len(list))
	for _, item := range list {
		out = append(out, item.report(ctx))
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": out})
}

func (s *Server) handleCreateSession(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if err := decode(r, &body); err != nil {
		writeError(w, err)
		return
	}
	if body.Name == "" {
		body.Name = DefaultSession
	}
	created, err := s.session(body.Name, true)
	if err != nil {
		writeError(w, err)
		return
	}
	ctx, cancel := withTimeout(r, 30*time.Second)
	defer cancel()
	writeJSON(w, http.StatusCreated, created.report(ctx))
}

func (s *Server) handleDeleteSession(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	ctx, cancel := withTimeout(r, 60*time.Second)
	defer cancel()
	if err := s.drop(ctx, name); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"closed": name})
}

func (s *Server) handleClose(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Session string `json:"session"`
	}
	if err := decode(r, &body); err != nil {
		writeError(w, err)
		return
	}
	name := body.Session
	if name == "" {
		name = r.URL.Query().Get("session")
	}
	if name == "" {
		name = DefaultSession
	}
	ctx, cancel := withTimeout(r, 60*time.Second)
	defer cancel()
	if err := s.drop(ctx, name); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"closed": name})
}

// ---- navigation and reading ------------------------------------------------

func (s *Server) handleGoto(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Session   string `json:"session"`
		URL       string `json:"url"`
		TimeoutMS *int   `json:"timeout_ms"`
	}
	if err := decode(r, &body); err != nil {
		writeError(w, err)
		return
	}
	if strings.TrimSpace(body.URL) == "" {
		writeError(w, fmt.Errorf("%w: url is required", errBadRequest))
		return
	}
	current, err := s.sessionFor(r, body.Session)
	if err != nil {
		writeError(w, err)
		return
	}
	current.mu.Lock()
	defer current.mu.Unlock()

	ctx, cancel := withTimeout(r, 120*time.Second)
	defer cancel()

	page, err := current.page(ctx)
	if err != nil {
		writeError(w, err)
		return
	}
	response, err := page.AgentNavigate(ctx, body.URL, body.TimeoutMS)
	if err != nil {
		writeError(w, err)
		return
	}
	url, _ := page.URL(ctx)
	title, _ := page.Title(ctx)
	out := map[string]any{"url": url, "title": title, "observation": page.AgentObservation(ctx, "")}
	if response != nil {
		out["status"] = response.Status()
		out["status_text"] = response.StatusText()
	}
	writeJSON(w, http.StatusOK, out)
}

// Tab commands use stable page IDs, not positions that can move when a tab closes.
func (s *Server) handleTabs(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Op  string `json:"op"`
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	if r.Method == "POST" {
		if err := decode(r, &body); err != nil {
			writeError(w, err)
			return
		}
	}
	current, err := s.sessionFor(r, "")
	if err != nil {
		writeError(w, err)
		return
	}
	current.mu.Lock()
	defer current.mu.Unlock()
	ctx, cancel := withTimeout(r, 90*time.Second)
	defer cancel()
	browserContext, err := current.browser.Context()
	if err != nil {
		writeError(w, err)
		return
	}
	tabs, err := browserContext.AgentTabs(ctx, body.Op, body.ID, body.URL)
	if err != nil {
		if err.Error() == "tab not found" {
			writeError(w, fmt.Errorf("%w: %v", errNotFound, err))
		} else if err.Error() == "unknown tab operation" {
			writeError(w, fmt.Errorf("%w: %v", errBadRequest, err))
		} else {
			writeError(w, err)
		}
		return
	}
	if body.Op == "close" {
		// Prune only snapshots whose logical tab no longer exists.
		live := map[string]bool{}
		for _, tab := range tabs {
			live[tab.ID] = true
		}
		for id := range current.hydration {
			if !live[id] {
				delete(current.hydration, id)
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"tabs": tabs})

}

func (s *Server) handlePage(w http.ResponseWriter, r *http.Request) {
	current, err := s.sessionFor(r, "")
	if err != nil {
		writeError(w, err)
		return
	}
	current.mu.Lock()
	defer current.mu.Unlock()
	ctx, cancel := withTimeout(r, 30*time.Second)
	defer cancel()
	page, err := current.page(ctx)
	if err != nil {
		writeError(w, err)
		return
	}
	url, err := page.URL(ctx)
	if err != nil {
		writeError(w, err)
		return
	}
	title, err := page.Title(ctx)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"url": url, "title": title})
}

func (s *Server) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	current, err := s.sessionFor(r, "")
	if err != nil {
		writeError(w, err)
		return
	}
	current.mu.Lock()
	defer current.mu.Unlock()

	ctx, cancel := withTimeout(r, 120*time.Second)
	defer cancel()

	page, err := current.page(ctx)
	if err != nil {
		writeError(w, err)
		return
	}

	query := r.URL.Query()
	options := &openwebhands.PageSnapshotOptions{}
	if query.Get("full") != "" {
		full := isTrue(query.Get("full"))
		options.Full = &full
	}
	// The private CLI daemon renders typed nodes; public HTTP uses its own text form.
	nativeCLI := s.opts.CLIExtras && (query.Get("format") == "" || query.Get("format") == "agent")
	render := func(tree *openwebhands.SnapshotResult) string {
		if nativeCLI {
			return tree.AgentCLI()
		}
		return tree.FormattedTree
	}
	format := openwebhands.SnapshotFormatOptions{MaxDepth: -1, Compact: isTrue(query.Get("compact")), Filter: query.Get("filter")}
	if raw := query.Get("context"); raw != "" {
		if n, e := strconv.Atoi(raw); e == nil && n >= 0 && n <= 12 && format.Filter != "" {
			format.Context = n
		} else {
			writeError(w, fmt.Errorf("%w: context requires a filter and an integer between 0 and 12", errBadRequest))
			return
		}
	}
	if raw := query.Get("max_depth"); raw != "" {
		if depth, err := strconv.Atoi(raw); err == nil {
			format.MaxDepth = depth
		}
	}
	waitMS := 0
	if raw := query.Get("wait_ms"); raw != "" {
		n, e := strconv.Atoi(raw)
		if e != nil || n < 0 || n > 30000 || format.Filter == "" {
			writeError(w, fmt.Errorf("%w: wait_ms requires a filter and an integer between 0 and 30000", errBadRequest))
			return
		}
		waitMS = n
	}
	tree, err := page.AwaitAgentSnapshot(ctx, time.Duration(waitMS)*time.Millisecond, func(c context.Context) (*openwebhands.SnapshotResult, error) {
		return current.snapshotScope(c, page, format.CaptureOptions(options), query.Get("selector"))
	}, func(tree *openwebhands.SnapshotResult) bool {
		return openwebhands.FormatSnapshotTree(render(tree), format) != ""
	})
	if err != nil {
		writeError(w, err)
		return
	}
	formatted := render(tree)
	if format.MaxDepth >= 0 || format.Filter != "" || format.Compact {
		formatted = openwebhands.FormatSnapshotTree(formatted, format)
	}
	switch query.Get("format") {
	case "markdown":
		formatted = openwebhands.Markdown(formatted)
	case "cli":
		formatted = openwebhands.CLITree(formatted)
	}

	if isTrue(query.Get("interactive")) {
		if nativeCLI {
			formatted = openwebhands.FilterAgentInteractive(formatted)
		} else {
			formatted = openwebhands.FormatSnapshotTree(formatted, openwebhands.SnapshotFormatOptions{MaxDepth: -1, Filter: `/^\s*(\[[0-9]+-[0-9]+\]|heading:|notice:)/`})
		}
	}
	url, _ := page.URL(ctx)
	title, _ := page.Title(ctx)
	if s.opts.CLIExtras {
		if meta, e := page.AgentAdvanced(ctx, "frame-meta", nil, nil); e == nil {
			if u, ok := meta["url"].(string); ok {
				url = u
			}
			if v, ok := meta["title"].(string); ok {
				title = v
			}
		}
	}
	out := map[string]any{"url": url, "title": title, "tree": formatted}
	if s.opts.CLIExtras && query.Get("selector") == "" && query.Get("filter") == "" && query.Get("max_depth") == "" && query.Get("interactive") == "" && query.Get("compact") == "" && query.Get("full") == "" && !isTrue(query.Get("delta")) {
		diff := current.snapshotDelta(page.PageID()+"|diff", formatted, url, false)
		if isTrue(query.Get("diff")) {
			diff["url"] = url
			diff["title"] = title
			writeJSON(w, http.StatusOK, diff)
			return
		}
	}
	if isTrue(query.Get("delta")) {
		optsKey := query
		optsKey.Del("force_full")
		key := page.PageID() + "|" + optsKey.Encode()
		result := current.snapshotDelta(key, formatted, url, isTrue(r.URL.Query().Get("force_full")))
		result["url"] = url
		result["title"] = title
		writeJSON(w, http.StatusOK, result)
		return
	}
	// The id → selector map is the machinery behind the ids. It is returned only
	// when asked for, because a caller that acts by id never needs to see it and a
	// caller that reads the tree would pay for it on every call.
	if isTrue(query.Get("ids")) {
		out["ids"] = tree.XPathMap
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleText(w http.ResponseWriter, r *http.Request) {
	current, err := s.sessionFor(r, "")
	if err != nil {
		writeError(w, err)
		return
	}
	current.mu.Lock()
	defer current.mu.Unlock()

	ctx, cancel := withTimeout(r, 60*time.Second)
	defer cancel()

	page, err := current.page(ctx)
	if err != nil {
		writeError(w, err)
		return
	}
	target, err := page.BindAgentTarget(ctx, "css", "body", "", 0)
	if err != nil {
		writeError(w, err)
		return
	}
	visible, err := page.InspectAgentTarget(ctx, target, "text", "")
	if err != nil {
		writeError(w, err)
		return
	}
	text, _ := visible.(string)
	url, _ := page.URL(ctx)
	writeJSON(w, http.StatusOK, map[string]any{"url": url, "text": text})
}

func (s *Server) handleEvaluate(w http.ResponseWriter, r *http.Request) {
	if !s.opts.AllowCode {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": "code mode is disabled", "code": http.StatusForbidden})
		return
	}
	var body struct {
		Session    string `json:"session"`
		Expression string `json:"expression"`
	}
	if err := decode(r, &body); err != nil {
		writeError(w, err)
		return
	}
	if strings.TrimSpace(body.Expression) == "" {
		writeError(w, fmt.Errorf("%w: expression is required", errBadRequest))
		return
	}
	current, err := s.sessionFor(r, body.Session)
	if err != nil {
		writeError(w, err)
		return
	}
	current.mu.Lock()
	defer current.mu.Unlock()

	ctx, cancel := withTimeout(r, 60*time.Second)
	defer cancel()

	page, err := current.page(ctx)
	if err != nil {
		writeError(w, err)
		return
	}
	raw, err := page.Evaluate(ctx, body.Expression)
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}

// ---- acting ----------------------------------------------------------------

// runAction is one entry of the actions array.
type runAction struct {
	Op string `json:"op"`
	agentTarget
	Value  string          `json:"value"`
	Values json.RawMessage `json:"values"`
	By     string          `json:"by"`
	Button string          `json:"button"`
}

func (s *Server) handleRun(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Session     string `json:"session"`
		Instruction string `json:"instruction"`
		Op          string `json:"op"`
		agentTarget
		Value     string          `json:"value"`
		Values    json.RawMessage `json:"values"`
		By        string          `json:"by"`
		Button    string          `json:"button"`
		DX        float64         `json:"dx"`
		DY        float64         `json:"dy"`
		TimeoutMS int             `json:"timeout_ms"`
		Actions   []runAction     `json:"actions"`
		Code      string          `json:"code"`
	}
	if err := decode(r, &body); err != nil {
		writeError(w, err)
		return
	}
	current, err := s.sessionFor(r, body.Session)
	if err != nil {
		writeError(w, err)
		return
	}
	current.mu.Lock()
	defer current.mu.Unlock()

	ctx, cancel := withTimeout(r, 180*time.Second)
	defer cancel()

	// A sentence, resolved by the matcher against the page it is on. No id and no
	// snapshot needed, which is the shape that makes this usable from a one-liner.
	if strings.TrimSpace(body.Instruction) != "" {
		result, err := current.client.Act(ctx, openwebhands.ActInstruction(body.Instruction), nil)
		if err != nil {
			writeError(w, err)
			return
		}
		completed := 0
		if result.Data.Success {
			completed = 1
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"completed":          completed,
			"url":                currentURL(ctx, current),
			"action_description": result.Data.ActionDescription,
			"message":            result.Data.Message,
		})
		return
	}

	if strings.TrimSpace(body.Code) != "" {
		if !s.opts.AllowCode {
			writeError(w, fmt.Errorf("%w: code mode is off for this server; start it with --allow-code", errBadRequest))
			return
		}
		page, err := current.page(ctx)
		if err != nil {
			writeError(w, err)
			return
		}
		result, err := page.RunCode(ctx, body.Code, &openwebhands.RunCodeOptions{})
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"value": result.Value, "logs": result.Logs})
		return
	}

	if body.Op == "wait-url" || body.Op == "wait-text" || body.Op == "wait-selector" {
		page, err := current.page(ctx)
		if err != nil {
			writeError(w, err)
			return
		}
		if err := waitForAgentCondition(ctx, current, page, runAction{Op: body.Op, agentTarget: body.agentTarget, Value: body.Value}, body.TimeoutMS); err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"completed": 1, "url": currentURL(ctx, current)})
		return
	}
	// Page-level commands need no snapshot or code execution.
	if body.ID == "" && body.Selector == "" && len(body.Actions) == 0 {
		switch body.Op {
		case "press", "keyboard-type", "scroll", "back", "forward", "reload":
			page, err := current.page(ctx)
			if err != nil {
				writeError(w, err)
				return
			}
			switch body.Op {
			case "press":
				if body.Value == "" {
					writeError(w, fmt.Errorf("%w: key is required", errBadRequest))
					return
				}
				err = page.KeyPress(ctx, body.Value, nil)
			case "keyboard-type":
				err = page.Type(ctx, body.Value, nil)
			case "scroll":
				err = page.Scroll(ctx, body.DX, body.DY)
			case "back":
				_, err = page.GoBack(ctx, nil)
			case "forward":
				_, err = page.GoForward(ctx, nil)
			case "reload":
				_, err = page.Reload(ctx, nil)
			}
			if err != nil {
				writeError(w, err)
				return
			}
			if body.Op == "back" || body.Op == "forward" || body.Op == "reload" {
				delete(current.hydration, page.PageID())
			}
			writeJSON(w, http.StatusOK, map[string]any{"completed": 1, "url": currentURL(ctx, current)})
			return
		}
	}

	// One action flat, or several in an array. The flat form exists because
	// {"op":"click","id":"0-15"} is the call an agent makes most, and wrapping it
	// in an array teaches nothing.
	actions := body.Actions
	if strings.TrimSpace(body.Op) != "" {
		actions = []runAction{{Op: body.Op, agentTarget: body.agentTarget, Value: body.Value, Values: body.Values, By: body.By, Button: body.Button}}
	}
	if len(actions) == 0 {
		writeError(w, fmt.Errorf("%w: pass exactly one of instruction, code or actions", errBadRequest))
		return
	}

	page, err := current.page(ctx)
	if err != nil {
		writeError(w, err)
		return
	}
	before, _ := page.URL(ctx)
	completed := 0
	for _, action := range actions {
		selector, err := current.resolveAgentTarget(ctx, page, action.agentTarget)
		if err != nil {
			writeError(w, err)
			return
		}
		if err := applyByID(ctx, page, selector, action); err != nil {
			writeError(w, err)
			return
		}
		completed++
	}

	observation := page.AgentObservation(ctx, before)
	writeJSON(w, http.StatusOK, map[string]any{"completed": completed, "url": observation.URL, "observation": observation})
}

// applyByID runs one action against the selector an id resolved to.
func applyByID(ctx context.Context, page *openwebhands.Page, selector string, action runAction) error {
	return page.RunBoundAction(ctx, selector, openwebhands.BoundAction{Op: action.Op, Value: action.Value, By: action.By, Button: action.Button, Values: action.Values})
}

// ---- extraction ------------------------------------------------------------

func (s *Server) handleExtract(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Session     string         `json:"session"`
		Instruction string         `json:"instruction"`
		Fields      []string       `json:"fields"`
		Schema      map[string]any `json:"schema"`
	}
	if err := decode(r, &body); err != nil {
		writeError(w, err)
		return
	}
	fields := body.Fields
	if len(fields) == 0 {
		for name := range body.Schema {
			fields = append(fields, name)
		}
	}
	if len(fields) == 0 {
		writeError(w, fmt.Errorf("%w: pass fields (or a schema whose keys are the fields)", errBadRequest))
		return
	}
	current, err := s.sessionFor(r, body.Session)
	if err != nil {
		writeError(w, err)
		return
	}
	current.mu.Lock()
	defer current.mu.Unlock()

	ctx, cancel := withTimeout(r, 60*time.Second)
	defer cancel()

	page, err := current.page(ctx)
	if err != nil {
		writeError(w, err)
		return
	}
	result, err := current.client.ExtractFields(ctx, body.Instruction, fields, &openwebhands.ExtractOptions{Page: page})
	if err != nil {
		writeError(w, err)
		return
	}
	var data any
	if err := json.Unmarshal(result.Data, &data); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": data, "metadata": result.Metadata})
}

// ---- capture ---------------------------------------------------------------

func (s *Server) handleScreenshot(w http.ResponseWriter, r *http.Request) {
	current, err := s.sessionFor(r, "")
	if err != nil {
		writeError(w, err)
		return
	}
	current.mu.Lock()
	defer current.mu.Unlock()

	ctx, cancel := withTimeout(r, 120*time.Second)
	defer cancel()

	page, err := current.page(ctx)
	if err != nil {
		writeError(w, err)
		return
	}
	full := isTrue(r.URL.Query().Get("full_page"))
	format := "png"
	if r.URL.Query().Get("format") == "jpeg" {
		format = "jpeg"
	}
	png, err := page.Screenshot(ctx, &openwebhands.ScreenshotOptions{FullPage: &full, Type: &format})
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/"+format)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(png)
}

func (s *Server) handlePDF(w http.ResponseWriter, r *http.Request) {
	current, err := s.sessionFor(r, "")
	if err != nil {
		writeError(w, err)
		return
	}
	current.mu.Lock()
	defer current.mu.Unlock()

	ctx, cancel := withTimeout(r, 120*time.Second)
	defer cancel()

	page, err := current.page(ctx)
	if err != nil {
		writeError(w, err)
		return
	}
	format := r.URL.Query().Get("format")
	options := &openwebhands.PagePDFOptions{}
	if format != "" {
		options.Format = &format
	}
	pdf, err := page.PDF(ctx, options)
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pdf)
}

// ---- helpers ---------------------------------------------------------------

// currentURL is the active page's url, or empty when the browser cannot say. A
// reporting field that fails must not fail the call that succeeded.
func currentURL(ctx context.Context, current *session) string {
	page, err := current.page(ctx)
	if err != nil {
		return ""
	}
	url, err := page.URL(ctx)
	if err != nil {
		return ""
	}
	return url
}

func isTrue(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}
