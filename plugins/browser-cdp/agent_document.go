package browser

import (
	"context"
	"fmt"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

// RenderedDocument uses the same strict target and visibility inspection as
// get text. It is a trusted built-in read capability, not an eval code mode.
func (t *CDPTab) RenderedDocument(ctx context.Context, opts contracts.ReadOptions) (contracts.RenderedDocument, error) {
	page, err := t.agentPage(ctx)
	if err != nil {
		return contracts.RenderedDocument{}, err
	}
	start, err := documentIdentity(page)
	if err != nil {
		return contracts.RenderedDocument{}, err
	}
	sel := "body"
	if opts.Main {
		for _, candidate := range []string{"main, [role=main]", "article"} {
			ref, err := t.AgentBindTarget(ctx, "css", candidate, "", 0)
			if err != nil {
				continue
			}
			if visible, err := t.AgentInspect(ctx, ref, "visible", ""); err == nil && visible == true {
				sel = candidate
				break
			}
		}
	}
	ref, err := t.AgentBindTarget(ctx, "css", sel, "", 0)
	if err != nil {
		return contracts.RenderedDocument{}, err
	}
	property := "text"
	if opts.Format == "markdown" {
		property = "read-html"
	}
	value, err := t.AgentInspect(ctx, ref, property, "")
	if err != nil {
		return contracts.RenderedDocument{}, err
	}
	content, ok := value.(string)
	if !ok || len(content) > 4<<20 {
		return contracts.RenderedDocument{}, fmt.Errorf("visible document exceeds 4 MiB or cannot be read")
	}
	end, err := documentIdentity(page)
	if err != nil || end != start {
		return contracts.RenderedDocument{}, fmt.Errorf("document changed while reading; try again")
	}
	meta, err := page.Context(ctx).Eval(`()=>({url:location.href,title:document.title})`)
	if err != nil || meta == nil {
		return contracts.RenderedDocument{}, fmt.Errorf("read page metadata: %v", err)
	}
	return contracts.RenderedDocument{URL: meta.Value.Get("url").Str(), Title: meta.Value.Get("title").Str(), Scope: sel, Content: content}, nil
}
