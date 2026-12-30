package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/AMRITO-KUNDU/openwebhands/sdk"
)

type agentTarget struct {
	ID       string `json:"id,omitempty"`
	Selector string `json:"selector,omitempty"`
	Kind     string `json:"kind,omitempty"`
	Name     string `json:"name,omitempty"`
	Index    int    `json:"index,omitempty"`
}

func (s *session) resolveAgentTarget(ctx context.Context, page *openwebhands.Page, t agentTarget) (string, error) {
	if t.ID == "" {
		if t.Selector == "" {
			return "", fmt.Errorf("%w: target is required", errBadRequest)
		}
		kind := t.Kind
		if kind == "" {
			kind = "css"
		}
		return page.BindAgentTarget(ctx, kind, t.Selector, t.Name, t.Index)
	}
	if t.Selector != "" {
		return "", fmt.Errorf("%w: supply either ref or selector", errBadRequest)
	}
	state, ok := s.hydration[page.PageID()]
	if !ok {
		return "", fmt.Errorf("%w: %s", errBadRequest, noHydratedSnapshotError)
	}
	url, err := page.URL(ctx)
	if err != nil {
		return "", err
	}
	if url != state.url {
		delete(s.hydration, page.PageID())
		return "", fmt.Errorf("%w: %s", errBadRequest, navigatedSnapshotError)
	}
	id := strings.TrimPrefix(strings.Trim(t.ID, "[]"), "@")
	if selector := state.xpathByID[id]; selector != "" {
		return selector, nil
	}
	// The native reference's sequence is unique within the running browser
	// process. Its shorter CLI alias can never pick a different hydration ID.
	if strings.HasPrefix(id, "e") {
		short := strings.TrimPrefix(id, "e")
		if selector := state.xpathByID[short]; selector != "" {
			return selector, nil
		}
		if _, err := strconv.ParseUint(short, 10, 64); err == nil {
			match := ""
			for key, selector := range state.xpathByID {
				if strings.HasSuffix(key, "-"+short) {
					if match != "" {
						return "", fmt.Errorf("%w: ambiguous ref", errBadRequest)
					}
					match = selector
				}
			}
			if match != "" {
				return match, nil
			}
		}
	}
	return "", fmt.Errorf("%w: "+staleSnapshotIDTemplate, errBadRequest, t.ID)
}

func (s *Server) handleAgentInspect(w http.ResponseWriter, r *http.Request) {
	var body struct {
		agentTarget
		Property  string `json:"property"`
		Attribute string `json:"attribute"`
		Session   string `json:"session"`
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
	ctx, cancel := withTimeout(r, 15*time.Second)
	defer cancel()
	page, err := current.page(ctx)
	if err != nil {
		writeError(w, err)
		return
	}
	prop := body.Property
	switch prop {
	case "text", "html", "value", "attr", "visible", "enabled", "checked", "box", "styles", "count":
	default:
		writeError(w, fmt.Errorf("%w: unsupported inspection property %q", errBadRequest, prop))
		return
	}
	if body.Selector == "" && body.ID == "" && prop == "text" {
		body.Selector = "body"
	}
	var value any
	if prop == "count" && body.ID == "" && (body.Kind == "" || body.Kind == "css") {
		value, err = page.AgentCount(ctx, body.Selector)
	} else {
		target, e := current.resolveAgentTarget(ctx, page, body.agentTarget)
		if e != nil {
			// CSS state checks have boolean false on genuinely missing targets, but
			// an ambiguous selector or stale ref must not be mistaken for false.
			if body.ID == "" && strings.Contains(e.Error(), "matched no element") && (prop == "visible" || prop == "enabled" || prop == "checked") {
				value = false
			} else {
				err = e
			}
		} else if prop == "count" {
			value = 1
		} else {
			value, err = page.InspectAgentTarget(ctx, target, prop, body.Attribute)
		}
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{prop: value})
}

func waitForAgentCondition(ctx context.Context, session *session, page *openwebhands.Page, action runAction, timeout int) error {
	if timeout <= 0 || timeout > 120000 {
		timeout = 25000
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Millisecond)
	defer cancel()
	var pattern *regexp.Regexp
	if action.Op == "wait-url" && strings.ContainsAny(action.Value, "*?") {
		q := regexp.QuoteMeta(action.Value)
		q = strings.ReplaceAll(q, `\*`, ".*")
		q = strings.ReplaceAll(q, `\?`, ".")
		pattern = regexp.MustCompile("^" + q + "$")
	}
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return fmt.Errorf("timed out waiting for %s", action.Op)
		}
		ready := false
		switch action.Op {
		case "wait-url":
			url, err := page.URL(ctx)
			if err == nil {
				if pattern != nil {
					ready = pattern.MatchString(url)
				} else {
					ready = strings.Contains(url, action.Value)
				}
			}
		case "wait-text":
			target, err := page.BindAgentTarget(ctx, "css", "body", "", 0)
			if err == nil {
				v, e := page.InspectAgentTarget(ctx, target, "text", "")
				if e == nil {
					ready = strings.Contains(fmt.Sprint(v), action.Value)
				}
			}
		case "wait-selector":
			target, err := session.resolveAgentTarget(ctx, page, agentTarget{ID: action.ID, Selector: action.Selector, Kind: action.Kind, Name: action.Name, Index: action.Index})
			if err != nil {
				if action.ID != "" || strings.Contains(err.Error(), "ambiguous") || strings.Contains(err.Error(), "invalid selector") {
					return err
				}
			} else {
				v, e := page.InspectAgentTarget(ctx, target, "visible", "")
				ready = e == nil && v == true
			}
		}
		if ready {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("timed out waiting for %s", action.Op)
		case <-ticker.C:
		}
	}
}

type deltaBaseline struct {
	Tree, URL string
	Revision  int
	Refs      map[string]string
}

var treeRefLine = regexp.MustCompile(`(?m)^\s*\[([0-9]+-[0-9]+)\]\s*(.*)$`)

func refsOf(tree string) map[string]string {
	refs := map[string]string{}
	for _, match := range treeRefLine.FindAllStringSubmatch(tree, -1) {
		refs[match[1]] = match[2]
	}
	for _, line := range strings.Split(tree, "\n") {
		if match := openwebhands.AgentCLIRef.FindStringSubmatch(line); match != nil {
			refs[match[1]] = strings.TrimSpace(line)
		}
	}
	return refs
}

// Structural delta over one previous tree per tab/format/scope. A large
// change, missing baseline or URL change returns the full tree.
func (s *session) snapshotDelta(key, tree, url string, force bool) map[string]any {
	if s.delta == nil {
		s.delta = map[string]deltaBaseline{}
	}
	if len(s.delta) >= 32 {
		if _, ok := s.delta[key]; !ok {
			for k := range s.delta {
				delete(s.delta, k)
				break
			}
		}
	}
	prior, exists := s.delta[key]
	refs := refsOf(tree)
	revision := prior.Revision + 1
	s.delta[key] = deltaBaseline{Tree: tree, URL: url, Revision: revision, Refs: refs}
	if !exists || force || prior.URL != url {
		return map[string]any{"kind": "full", "revision": revision, "tree": tree}
	}
	if prior.Tree == tree {
		s.delta[key] = prior
		return map[string]any{"kind": "unchanged", "revision": prior.Revision, "baseRevision": prior.Revision}
	}
	a, b := strings.Split(prior.Tree, "\n"), strings.Split(tree, "\n")
	start := 0
	for start < len(a) && start < len(b) && a[start] == b[start] {
		start++
	}
	endA, endB := len(a), len(b)
	for endA > start && endB > start && a[endA-1] == b[endB-1] {
		endA--
		endB--
	}
	lines := append([]string{}, b[start:endB]...)
	// Sending a large replacement isn't useful compression.
	if len(strings.Join(lines, "\n")) > len(tree)*3/4 {
		return map[string]any{"kind": "full", "revision": revision, "tree": tree}
	}
	changes := []map[string]any{}
	keys := make([]string, 0, len(refs)+len(prior.Refs))
	seen := map[string]bool{}
	for id := range refs {
		keys = append(keys, id)
		seen[id] = true
	}
	for id := range prior.Refs {
		if !seen[id] {
			keys = append(keys, id)
		}
	}
	sort.Strings(keys)
	for _, id := range keys {
		old, was := prior.Refs[id]
		now, is := refs[id]
		switch {
		case was && !is:
			changes = append(changes, map[string]any{"op": "remove", "ref": id})
		case !was && is:
			changes = append(changes, map[string]any{"op": "add", "ref": id, "value": now})
		case was && is && old != now:
			changes = append(changes, map[string]any{"op": "replace", "ref": id, "value": now})
		}
	}
	return map[string]any{"kind": "delta", "revision": revision, "baseRevision": prior.Revision, "changes": changes, "treeChange": map[string]any{"startLine": start, "deleteCount": endA - start, "lines": lines}}
}

func (s *session) snapshotScope(ctx context.Context, page *openwebhands.Page, options *openwebhands.PageSnapshotOptions, scope string) (*openwebhands.SnapshotResult, error) {
	if scope == "" {
		return s.snapshot(ctx, page, options)
	}
	scoped, ok := any(page).(interface {
		AgentSnapshotScoped(context.Context, *openwebhands.PageSnapshotOptions, string) (*openwebhands.SnapshotResult, error)
	})
	if !ok {
		return nil, fmt.Errorf("native scoped snapshots are unavailable")
	}
	tree, err := scoped.AgentSnapshotScoped(ctx, options, scope)
	if err != nil {
		return nil, err
	}
	url, err := page.URL(ctx)
	if err != nil {
		return nil, err
	}
	s.hydration[page.PageID()] = hydration{url: url, xpathByID: tree.XPathMap}
	return tree, nil
}

// URL reads render in a disposable tab, leaving the caller's active tab and
// reference hydration in place. This is not a markdown-first HTTP fetch.
func (s *Server) handleAgentRead(w http.ResponseWriter, r *http.Request) {
	var body struct {
		URL     string `json:"url"`
		Session string `json:"session"`
		Format  string `json:"format"`
		Main    bool   `json:"main"`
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
	ctx, cancel := withTimeout(r, 60*time.Second)
	defer cancel()
	active, err := current.page(ctx)
	if err != nil {
		writeError(w, err)
		return
	}
	page := active
	if body.URL != "" {
		bc, e := current.browser.Context()
		if e != nil {
			writeError(w, e)
			return
		}
		page, e = bc.NewPage(ctx)
		if e != nil {
			writeError(w, e)
			return
		}
		defer func() {
			c, stop := context.WithTimeout(context.Background(), 5*time.Second)
			defer stop()
			_ = page.Close(c)
			_ = bc.SetActivePage(c, active)
		}()
		if _, e = page.Goto(ctx, body.URL, nil); e != nil {
			writeError(w, e)
			return
		}
	}
	result, err := page.ReadContent(ctx, contracts.ReadOptions{Format: body.Format, Main: body.Main})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleAgentDownload(w http.ResponseWriter, r *http.Request) {
	var body struct {
		agentTarget
		Session string `json:"session"`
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
	ctx, cancel := withTimeout(r, 30*time.Second)
	defer cancel()
	page, err := current.page(ctx)
	if err != nil {
		writeError(w, err)
		return
	}
	target, err := current.resolveAgentTarget(ctx, page, body.agentTarget)
	if err != nil {
		writeError(w, err)
		return
	}
	data, err := page.AgentDownload(ctx, target)
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
func (s *Server) handleAgentDrag(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Source  agentTarget `json:"source"`
		Dest    agentTarget `json:"dest"`
		Session string      `json:"session"`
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
	ctx, cancel := withTimeout(r, 15*time.Second)
	defer cancel()
	page, err := current.page(ctx)
	if err != nil {
		writeError(w, err)
		return
	}
	a, err := current.resolveAgentTarget(ctx, page, body.Source)
	if err != nil {
		writeError(w, err)
		return
	}
	b, err := current.resolveAgentTarget(ctx, page, body.Dest)
	if err != nil {
		writeError(w, err)
		return
	}
	if err := page.AgentDrag(ctx, a, b); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"completed": 1})
}
