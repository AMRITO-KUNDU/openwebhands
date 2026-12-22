package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// Reaching the controls a top-level query cannot: iframes, cross-origin frames
// and open shadow roots. Each element comes back with a path that can be
// re-resolved later, because a handle that cannot be re-resolved is a dead end.

// DeepScan returns every interactive element in the page - top document, open
// shadow roots, and iframes including cross-origin ones - each with a path that
// can be re-resolved.
func (t *CDPTab) DeepScan(ctx context.Context) (out []contracts.DeepElement, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("deep scan interrupted: %v", p)
		}
	}()
	if err := t.Ensure(ctx); err != nil {
		return nil, err
	}
	if err := t.scanFrame(ctx, t.Page, nil, 0, "", &out); err != nil {
		// Report it. A swallowed scan error reads as "nothing is on this page",
		// which sends the caller looking for a problem that is ours, not the
		// page's.
		return out, err
	}
	return out, nil
}

func (t *CDPTab) scanFrame(ctx context.Context, page *rod.Page, frameSels []string, depth int, topFrame string, out *[]contracts.DeepElement) error {
	if page == nil {
		return fmt.Errorf("scanning a nil frame")
	}
	if depth > 4 || len(*out) >= 80 {
		return nil
	}
	// Bound the scan. An unbounded evaluation here makes map and find hang on a
	// heavy page with nothing to show for it.
	bctx, cancel := context.WithTimeout(ctx, defaultActionTimeout)
	defer cancel()
	raw, err := page.Context(bctx).Eval(asJSFunc(scanFrameJS))
	if err != nil {
		return fmt.Errorf("scanning the page: %w", err)
	}
	var res struct {
		Els []struct {
			Role  string               `json:"role"`
			Name  string               `json:"name"`
			Ctx   string               `json:"ctx"`
			Steps []contracts.DeepStep `json:"steps"`
		} `json:"els"`
		Frames []string `json:"frames"`
	}
	if s := raw.Value.Str(); s != "" {
		if err := json.Unmarshal([]byte(s), &res); err != nil {
			return fmt.Errorf("reading the scan result: %w", err)
		}
	}
	// Visit child frames before collecting this document's elements. A long
	// navigation or footer can otherwise consume the bounded deep-scan budget
	// before controls inside an iframe are reached.
	for _, fsel := range res.Frames {
		start := len(*out)
		err := recoverFramePanic(func() error {
			ifr, err := page.Context(ctx).Element(fsel)
			if err != nil || ifr == nil {
				return nil // a frame that vanished is not a scan failure
			}
			child, err := ifr.Frame()
			if err != nil || child == nil {
				return nil
			}
			next := make([]string, len(frameSels), len(frameSels)+1)
			copy(next, frameSels)
			next = append(next, fsel)
			// The top-most frame is the one the tree knows about; a nested frame
			// still hangs under the iframe a person can see.
			top := topFrame
			if depth == 0 {
				if xpath, err := t.xpathOf(ctx, ifr); err == nil {
					top = xpath
				}
			}
			return t.scanFrame(ctx, child, next, depth+1, top, out)
		})
		if err != nil {
			// Drop any partial results from the frame whose execution context
			// disappeared; keep scanning the parent and its remaining frames.
			*out = (*out)[:start]
		}
	}
	for _, e := range res.Els {
		*out = append(*out, contracts.DeepElement{
			Role: e.Role, Name: e.Name, Context: e.Ctx, Frame: topFrame,
			Path: contracts.DeepPath{Frames: frameSels, Steps: e.Steps},
		})
	}
	return nil
}

func (t *CDPTab) scrollFramePathIntoView(ctx context.Context, frames []string) error {
	cur := t.Page.Context(ctx)
	for _, selector := range frames {
		iframe, err := cur.Element(selector)
		if err != nil {
			return fmt.Errorf("frame %q not found: %w", selector, err)
		}
		if err := iframe.Context(ctx).ScrollIntoView(); err != nil {
			return err
		}
		child, err := iframe.Frame()
		if err != nil {
			return err
		}
		cur = child.Context(ctx)
	}
	return nil
}

// toTopLevelPoint maps a point in the final frame's viewport to the top-level
// page's viewport. CDP mouse input is dispatched to the top-level target, while
// getBoundingClientRect inside an iframe is local to that frame.
func (t *CDPTab) toTopLevelPoint(ctx context.Context, frames []string, x, y float64) (float64, float64, error) {
	if len(frames) == 0 {
		return x, y, nil
	}
	cur := t.Page.Context(ctx)
	offsetX, offsetY := 0.0, 0.0
	scaleX, scaleY := 1.0, 1.0
	for _, selector := range frames {
		iframe, err := cur.Element(selector)
		if err != nil {
			return 0, 0, fmt.Errorf("frame %q not found: %w", selector, err)
		}
		res, err := iframe.Context(ctx).Eval(`() => {
			const r = this.getBoundingClientRect();
			const sx = this.offsetWidth ? r.width / this.offsetWidth : 1;
			const sy = this.offsetHeight ? r.height / this.offsetHeight : 1;
			return [r.left, r.top, sx, sy, this.clientLeft, this.clientTop];
		}`)
		if err != nil {
			return 0, 0, err
		}
		if res == nil || len(res.Value.Arr()) < 6 {
			return 0, 0, fmt.Errorf("could not measure frame %q", selector)
		}
		v := res.Value.Arr()
		left, top := v[0].Num(), v[1].Num()
		frameScaleX, frameScaleY := v[2].Num(), v[3].Num()
		if frameScaleX <= 0 || frameScaleY <= 0 {
			return 0, 0, fmt.Errorf("frame %q has an invalid size", selector)
		}
		offsetX += (left + v[4].Num()*frameScaleX) * scaleX
		offsetY += (top + v[5].Num()*frameScaleY) * scaleY
		scaleX *= frameScaleX
		scaleY *= frameScaleY
		child, err := iframe.Frame()
		if err != nil {
			return 0, 0, err
		}
		cur = child.Context(ctx)
	}
	return offsetX + x*scaleX, offsetY + y*scaleY, nil
}

// findByAccessibilityRoleName resolves the same role/name pair that mapping
// exposed, using Chrome's own computed accessible name instead of recomputing it
// from DOM text. This matters for names composed from hidden labels, aria-hidden
// descendants, and other browser-specific accessible-name rules.
func (t *CDPTab) findByAccessibilityRoleName(ctx context.Context, role, name string, nth int) (*rod.Element, error) {
	if nth < 1 {
		nth = 1
	}
	page := t.Page.Context(ctx)
	tree, err := (proto.AccessibilityGetFullAXTree{}).Call(page)
	if err != nil {
		return nil, fmt.Errorf("reading native accessibility tree: %w", err)
	}
	wantName := strings.Join(strings.Fields(name), " ")
	matched := 0
	for _, node := range tree.Nodes {
		if node.Ignored || node.Role == nil || node.Name == nil || node.BackendDOMNodeID == 0 {
			continue
		}
		if role != "*" && node.Role.Value.Str() != role {
			continue
		}
		if strings.Join(strings.Fields(node.Name.Value.Str()), " ") != wantName {
			continue
		}
		matched++
		if matched != nth {
			continue
		}
		resolved, err := (proto.DOMResolveNode{BackendNodeID: node.BackendDOMNodeID}).Call(page)
		if err != nil {
			return nil, fmt.Errorf("resolving native accessibility node: %w", err)
		}
		if resolved == nil || resolved.Object == nil {
			return nil, fmt.Errorf("native accessibility node has no DOM object")
		}
		el, err := page.ElementFromObject(resolved.Object)
		if err != nil {
			return nil, fmt.Errorf("wrapping native accessibility node: %w", err)
		}
		return el, nil
	}
	return nil, fmt.Errorf("no native accessibility element with role=%q name=%q (found %d)", role, name, matched)
}
