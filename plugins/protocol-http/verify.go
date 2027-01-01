package httpapi

import (
	"fmt"
	"net/http"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/sdk"
)

func (s *Server) handleAgentVerify(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Session string                        `json:"session"`
		Expect  openwebhands.AgentExpectation `json:"expect"`
	}
	if err := decode(r, &body); err != nil {
		writeError(w, err)
		return
	}
	if err := body.Expect.Validate(); err != nil {
		writeError(w, fmt.Errorf("%w: %v", errBadRequest, err))
		return
	}
	current, err := s.sessionFor(r, body.Session)
	if err != nil {
		writeError(w, err)
		return
	}
	current.mu.Lock()
	defer current.mu.Unlock()
	ctx, cancel := withTimeout(r, 6*time.Second)
	defer cancel()
	page, err := current.page(ctx)
	if err != nil {
		writeError(w, err)
		return
	}
	result, err := page.AgentVerify(ctx, body.Expect)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
