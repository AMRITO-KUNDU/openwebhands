package browser

import (
	"context"
	"fmt"
	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/go-rod/rod"
	"strings"
)

func (t *CDPTab) advancedFrames(ctx context.Context, group string, args []string, options map[string]string) (map[string]any, error) {
	invalid := newNativeCommand(t, ctx).invalid
	switch group {
	case "frame":
		if len(args) != 1 {
			return invalid("frame <selector|ref|main>")
		}
		if args[0] == "main" {
			t.agentFrameChain = nil
			t.agentFrameDocument = ""
			return map[string]any{"completed": 1}, nil
		}
		page, e := t.agentPage(ctx)
		if e != nil {
			return nil, e
		}
		var el *rod.Element
		if strings.HasPrefix(args[0], contracts.AgentRefPrefix) || strings.HasPrefix(args[0], contracts.BoundRefPrefix) {
			el, e = t.resolveRod(ctx, args[0])
			if e != nil {
				return nil, e
			}
			if el.Page().FrameID != page.FrameID {
				return nil, fmt.Errorf("frame target is outside current frame")
			}
		} else {
			els, err := page.Elements(args[0])
			if err != nil {
				return nil, err
			}
			if len(els) != 1 {
				return nil, fmt.Errorf("frame selector must match exactly one element")
			}
			el = els[0]
		}
		node, e := el.Describe(0, false)
		if e != nil {
			return nil, e
		}
		if node == nil || node.FrameID == "" || (node.NodeName != "IFRAME" && node.NodeName != "FRAME") {
			return nil, fmt.Errorf("target is not a frame")
		}
		child, e := el.Frame()
		if e != nil {
			return nil, e
		}
		doc, e := documentIdentity(child)
		if e != nil {
			return nil, e
		}
		if len(t.agentFrameChain) >= 8 {
			return nil, fmt.Errorf("maximum frame depth exceeded")
		}
		t.agentFrameChain = append(t.agentFrameChain, node.BackendNodeID)
		t.agentFrameDocument = doc
		return map[string]any{"completed": 1}, nil

	case "frame-meta":
		if len(args) != 0 {
			return invalid("frame-meta")
		}
		page, e := t.agentPage(ctx)
		if e != nil {
			return nil, e
		}
		r, e := page.Eval(`()=>({title:document.title,url:location.href})`)
		if e != nil {
			return nil, e
		}
		var meta map[string]any
		if e = r.Value.Unmarshal(&meta); e != nil {
			return nil, e
		}
		return meta, nil

	case "cdp-url":
		u, e := t.AgentCDPURL(ctx)
		return map[string]any{"cdp-url": u}, e

	default:
		return nil, fmt.Errorf("unsupported frames command %q", group)
	}
}
