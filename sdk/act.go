package stagehand

import (
	"context"
	"fmt"
	"strings"

	"openwebhands/contracts"
)

// Observe lists what can be done to the page, best match first.
//
// With an empty instruction it returns every interactive element, which is what
// Stagehand does and what a caller wants when it has arrived on an unfamiliar
// page and needs to see the shape of it.
func (s *Stagehand) Observe(ctx context.Context, instruction string, opts ...ObserveOptions) ([]Action, error) {
	var o ObserveOptions
	if len(opts) > 0 {
		o = opts[0]
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.readyLocked(); err != nil {
		return nil, err
	}
	ctx, cancel := s.deadline(ctx, o.TimeoutMS)
	defer cancel()

	instruction = expand(instruction, o.Variables)
	snap, err := s.look(ctx, contracts.SnapshotOptions{
		Root:   o.Selector,
		Ignore: o.IgnoreSelectors,
	})
	if err != nil {
		return nil, fmt.Errorf("observe: %w", err)
	}

	if s.opts.Model != nil {
		out, err := s.opts.Model.Observe(ctx, instruction, snap)
		if err != nil {
			return nil, fmt.Errorf("observe: model: %w", err)
		}
		return out, nil
	}

	if strings.TrimSpace(instruction) == "" {
		// No instruction means "show me everything", not "show me ten things".
		return snap.Actions, nil
	}
	limit := o.Limit
	if limit <= 0 {
		limit = 10
	}
	return rank(instruction, snap, limit), nil
}

// Act performs the action an instruction describes.
//
// It returns a result rather than an error when the page simply does not offer
// that action: "no element matches" is an answer, not a failure of the call, and
// a caller should be able to tell the two apart. Infrastructure problems — no
// browser, a timeout, a tab that died — come back as the error.
func (s *Stagehand) Act(ctx context.Context, instruction string, opts ...ActOptions) (*ActResult, error) {
	var o ActOptions
	if len(opts) > 0 {
		o = opts[0]
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.readyLocked(); err != nil {
		return nil, err
	}
	ctx, cancel := s.deadline(ctx, o.TimeoutMS)
	defer cancel()

	instruction = expand(instruction, o.Variables)
	if strings.TrimSpace(instruction) == "" {
		return &ActResult{Message: "an instruction is required", Actions: []Action{}}, nil
	}

	snap, err := s.look(ctx, contracts.SnapshotOptions{})
	if err != nil {
		return nil, fmt.Errorf("act: %w", err)
	}

	var chosen Action
	if s.opts.Model != nil {
		chosen, err = s.opts.Model.Act(ctx, instruction, snap)
		if err != nil {
			return nil, fmt.Errorf("act: model: %w", err)
		}
	} else {
		ranked := rank(instruction, snap, 1)
		if len(ranked) == 0 {
			return &ActResult{
				Message: fmt.Sprintf("nothing on the page matches %q — call observe to see what is available", instruction),
				Actions: []Action{},
			}, nil
		}
		chosen = ranked[0]
	}
	deriveArguments(instruction, &chosen)
	return s.perform(ctx, chosen)
}

// ActAction runs one Action exactly as given: no instruction, no matching, no
// model. This is the deterministic path, and the one a caller uses when it has
// already decided — replaying a known-good step, or acting on an Action it got
// from Observe a moment ago.
func (s *Stagehand) ActAction(ctx context.Context, a Action) (*ActResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.readyLocked(); err != nil {
		return nil, err
	}
	ctx, cancel := s.deadline(ctx, 0)
	defer cancel()
	return s.perform(ctx, a)
}

// perform runs one action. The caller holds s.mu.
func (s *Stagehand) perform(ctx context.Context, a Action) (*ActResult, error) {
	method := strings.ToLower(strings.TrimSpace(a.Method))
	needsSelector := method != "press" && method != "scroll" && method != "goto" && method != "navigate" && method != "eval" && method != "evaluate"
	if needsSelector && a.Selector == "" {
		return &ActResult{Message: "the action has no selector", Actions: []Action{a}}, nil
	}

	msg, err := s.runner.Run(ctx, s.tab, a)
	if err != nil {
		return &ActResult{
			Message:           err.Error(),
			ActionDescription: a.Description,
			Actions:           []Action{a},
		}, nil
	}
	s.opts.Logger("act: %s", msg)
	return &ActResult{
		Success:           true,
		Message:           msg,
		ActionDescription: a.Description,
		Actions:           []Action{a},
	}, nil
}

// deriveArguments fills in a method's operands from the instruction itself.
//
// A model would read "fill the email with hi@example.com" and hand back both the
// element and the value. Without one, the value is already in the sentence — it
// is the part after "with", or inside quotes — so it is taken from there rather
// than left empty. An action that resolves the right element and then types
// nothing is the worst of both worlds: it looks like it worked.
//
// Only methods that need an operand are touched, and only when the action does
// not already carry one, so a caller that passed its own arguments keeps them.
func deriveArguments(instruction string, a *Action) {
	if len(a.Arguments) > 0 {
		return
	}
	switch strings.ToLower(a.Method) {
	case "fill", "type", "select", "press", "upload", "drag", "scroll", "goto", "navigate", "eval", "evaluate":
	default:
		return
	}
	lower := strings.ToLower(instruction)

	// A quoted value is unambiguous, so it wins over every marker below.
	for _, pair := range [][2]string{{`"`, `"`}, {`'`, `'`}, {"\u201c", "\u201d"}} {
		if i := strings.Index(instruction, pair[0]); i >= 0 {
			rest := instruction[i+len(pair[0]):]
			if j := strings.Index(rest, pair[1]); j > 0 {
				if v := strings.TrimSpace(rest[:j]); v != "" {
					a.Arguments = []string{v}
					return
				}
			}
		}
	}

	// press takes a key name, not a phrase.
	if strings.ToLower(a.Method) == "press" {
		if i := strings.Index(lower, "press "); i >= 0 {
			fields := strings.Fields(instruction[i+len("press "):])
			if len(fields) > 0 {
				a.Arguments = []string{strings.Trim(fields[0], ".,:;!?\"'")}
				return
			}
		}
		return
	}

	for _, marker := range []string{" with ", " as ", " to ", " into it ", " = "} {
		if i := strings.Index(lower, marker); i >= 0 {
			v := strings.TrimSpace(instruction[i+len(marker):])
			v = strings.Trim(v, " \t.,;:!?\"'")
			if v != "" {
				a.Arguments = []string{v}
				return
			}
		}
	}

	// "type hello into the field": the value sits before the locator phrase.
	for _, marker := range []string{" into ", " in the ", " in ", " on the "} {
		if i := strings.Index(lower, marker); i >= 0 {
			head := strings.Fields(strings.TrimSpace(instruction[:i]))
			if len(head) > 1 {
				head = head[1:] // drop the leading verb
			}
			if v := strings.Trim(strings.Join(head, " "), " \t.,;:!?\"'"); v != "" {
				a.Arguments = []string{v}
				return
			}
		}
	}
}
