package stagehand

import (
	"context"
	"fmt"
	"strings"
)

// Agent runs a task as a sequence of steps.
//
// Stagehand's agent is autonomous: it plans, acts, and re-plans with a model in
// the loop, and can drive the page by coordinates (CUA) or a mix of both. This
// build ships the DOM mode, deterministic, and refuses the other two by name
// instead of pretending — a coordinate agent without a vision model would click
// at guesses.
//
// Without an injected Model, the plan is the task split on its own conjunctions.
// That handles "fill the email, then click submit" honestly. It does not handle
// "get me the cheapest flight", and it says so rather than looping.
type Agent struct {
	s   *Stagehand
	cfg AgentConfig
}

// Agent builds an agent over this browser, in Stagehand's shape:
// stagehand.Agent().Execute(ctx, task).
func (s *Stagehand) Agent(cfg ...AgentConfig) *Agent {
	c := AgentConfig{}
	if len(cfg) > 0 {
		c = cfg[0]
	}
	if c.MaxSteps <= 0 {
		c.MaxSteps = 10
	}
	if c.Mode == "" {
		c.Mode = "DOM"
	}
	return &Agent{s: s, cfg: c}
}

// Execute runs the task, one step at a time, and stops at the first step that
// does not succeed — carrying on past a failed step is how an agent ends up
// filling a form it never opened.
func (a *Agent) Execute(ctx context.Context, task string) (*AgentResult, error) {
	switch strings.ToUpper(strings.TrimSpace(a.cfg.Mode)) {
	case "DOM", "":
	case "CUA", "HYBRID":
		return nil, fmt.Errorf("agent mode %q needs coordinate or vision actions this build does not ship; use DOM", a.cfg.Mode)
	default:
		return nil, fmt.Errorf("unknown agent mode %q (use DOM)", a.cfg.Mode)
	}

	task = expand(task, a.cfg.Variables)
	if strings.TrimSpace(task) == "" {
		return &AgentResult{Message: "a task is required"}, nil
	}

	res := &AgentResult{}
	if a.s.opts.Model != nil {
		snap, err := a.s.Page().Snapshot(ctx)
		if err != nil {
			return nil, fmt.Errorf("agent: read the page: %w", err)
		}
		plan, err := a.s.opts.Model.Plan(ctx, task, snap)
		if err != nil {
			return nil, fmt.Errorf("agent: model: %w", err)
		}
		res.Plan = plan
	} else {
		res.Plan = splitPlan(task)
	}

	for i, step := range res.Plan {
		if i >= a.cfg.MaxSteps {
			res.Message = fmt.Sprintf("stopped after %d of %d steps", i, len(res.Plan))
			return res, nil
		}
		r, err := a.s.Act(ctx, step, ActOptions{Variables: a.cfg.Variables})
		if err != nil {
			return nil, fmt.Errorf("agent: step %d: %w", i+1, err)
		}
		res.Steps = i + 1
		res.Actions = append(res.Actions, r.Actions...)
		if !r.Success {
			res.Message = fmt.Sprintf("step %d of %d (%q) failed: %s", i+1, len(res.Plan), step, r.Message)
			return res, nil
		}
	}

	res.Success = true
	if len(res.Plan) == 0 {
		res.Message = "nothing to do"
	} else {
		res.Message = fmt.Sprintf("completed %d step(s)", res.Steps)
	}
	return res, nil
}

// splitPlan cuts a task into steps at the conjunctions a person actually writes
// when they mean "do this, then that".
func splitPlan(task string) []string {
	seps := []string{" then ", "; ", " and then ", " after that ", " and "}
	parts := []string{task}
	for _, sep := range seps {
		var next []string
		for _, p := range parts {
			for _, piece := range strings.Split(p, sep) {
				if s := strings.TrimSpace(piece); s != "" {
					next = append(next, s)
				}
			}
		}
		parts = next
	}
	return parts
}
