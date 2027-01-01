package openwebhands

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// AgentExpectation is a caller-supplied condition, never a guessed goal.
type AgentExpectation struct {
	Text        string `json:"text,omitempty"`
	URLContains string `json:"url_contains,omitempty"`
}

func (e AgentExpectation) Validate() error {
	if (e.Text != "" && strings.TrimSpace(e.Text) == "") || (e.URLContains != "" && strings.TrimSpace(e.URLContains) == "") {
		return fmt.Errorf("expectation fields cannot contain only whitespace")
	}
	if strings.TrimSpace(e.Text) == "" && strings.TrimSpace(e.URLContains) == "" {
		return fmt.Errorf("expectation requires text or url_contains")
	}
	if len(e.Text) > 4096 || len(e.URLContains) > 4096 {
		return fmt.Errorf("expectation exceeds 4096 bytes")
	}
	return nil
}

// AgentVerification says whether the requested conditions were observed.
// It does not assert that the previous action caused them.
type AgentVerification struct {
	State       string `json:"state"`
	Matched     bool   `json:"matched"`
	TextMatched *bool  `json:"text_matched,omitempty"`
	URLMatched  *bool  `json:"url_matched,omitempty"`
}

// AgentVerify observes only; it never replays an action or executes caller code.
// Visible text uses the same native inspection path as wait-text.
func (p *Page) AgentVerify(ctx context.Context, e AgentExpectation) (AgentVerification, error) {
	if err := e.Validate(); err != nil {
		return AgentVerification{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	result := AgentVerification{State: "unavailable"}
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()
	for {
		all := true
		available := true
		if e.URLContains != "" {
			u, err := p.URL(ctx)
			v := err == nil && strings.Contains(u, e.URLContains)
			if err != nil {
				available = false
				result.URLMatched = nil
			} else {
				result.URLMatched = &v
			}
			all = all && v
		}
		if e.Text != "" {
			target, err := p.BindAgentTarget(ctx, "css", "body", "", 0)
			var v any
			if err == nil {
				v, err = p.InspectAgentTarget(ctx, target, "text", "")
			}
			text, ok := v.(string)
			matched := err == nil && ok && strings.Contains(text, e.Text)
			if err != nil || !ok {
				available = false
				result.TextMatched = nil
			} else {
				result.TextMatched = &matched
			}
			all = all && matched
		}
		if all && available {
			result.State = "verified"
			result.Matched = true
			return result, nil
		}
		if available {
			result.State = "not_observed"
		} else {
			result.State = "unavailable"
		}
		select {
		case <-ctx.Done():
			return result, nil
		case <-ticker.C:
		}
	}
}
