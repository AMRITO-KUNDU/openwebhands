package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// CLI-only route. The public HTTP SDK surface is deliberately unchanged.
func (s *Server) handleAdvanced(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Group   string            `json:"group"`
		Args    []string          `json:"args"`
		Options map[string]string `json:"options"`
		Target  agentTarget       `json:"target"`
	}
	if err := decode(r, &body); err != nil {
		writeError(w, err)
		return
	}
	if (body.Group == "eval" || body.Group == "wait-fn") && !s.opts.AllowCode {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": "code mode is disabled", "code": http.StatusForbidden})
		return
	}
	timeout := 15 * time.Second
	if body.Group == "trace" || body.Group == "profiler" {
		timeout = 60 * time.Second
	}
	if body.Group == "wait-fn" || body.Group == "wait-load" {
		timeout = 25 * time.Second
		if value := body.Options["--timeout"]; value != "" {
			ms, e := strconv.Atoi(value)
			if e != nil || ms <= 0 || ms > 120000 {
				writeError(w, fmt.Errorf("%w: invalid wait timeout", errBadRequest))
				return
			}
			timeout = time.Duration(ms) * time.Millisecond
		}
	}
	current, err := s.sessionFor(r, "")
	if err != nil {
		writeError(w, err)
		return
	}
	current.mu.Lock()
	defer current.mu.Unlock()
	ctx, cancel := withTimeout(r, timeout)
	defer cancel()
	page, err := current.page(ctx)
	if err != nil {
		writeError(w, err)
		return
	}
	if body.Group == "highlight" || (body.Group == "frame" && (body.Target.ID != "" || body.Target.Selector != "")) {
		target, e := current.resolveAgentTarget(ctx, page, body.Target)
		if e != nil {
			writeError(w, e)
			return
		}
		body.Args = []string{target}
	} else if body.Target.ID != "" || body.Target.Selector != "" {
		writeError(w, fmt.Errorf("%w: unexpected target", errBadRequest))
		return
	}
	result, err := page.RunCommand(ctx, body.Group, body.Args, body.Options, s.opts.AllowCode)
	if err != nil {
		writeError(w, err)
		return
	}
	if body.Group == "frame" {
		delete(current.hydration, page.PageID())
		for key := range current.delta {
			if strings.HasPrefix(key, page.PageID()+"|") {
				delete(current.delta, key)
			}
		}
	}
	writeJSON(w, http.StatusOK, result)
}
