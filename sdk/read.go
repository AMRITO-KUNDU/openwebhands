package openwebhands

import (
	"context"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

// ReadContent reads rendered document content, not the agent action tree.
// The reader is replaceable through EnginePlugins, with no extra process.
func (p *Page) ReadContent(ctx context.Context, options contracts.ReadOptions) (contracts.ReadResult, error) {
	return p.browser.reader.Read(ctx, p.tab, options)
}
