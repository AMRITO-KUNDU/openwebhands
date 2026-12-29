package openwebhands

import (
	"context"
	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

// RunCommand dispatches through the single registry, enforcing the caller's
// code policy before invoking the selected provider.
func (p *Page) RunCommand(ctx context.Context, group string, args []string, options map[string]string, allowCode bool) (map[string]any, error) {
	p.commandOnce.Do(func() {
		var defaults []contracts.CommandPlugin
		if provider, ok := p.tab.(contracts.CommandProvider); ok {
			defaults = provider.CommandPlugins()
		}
		p.commands, p.commandErr = contracts.NewCommandRegistry(defaults, p.browser.commandOverrides)
	})
	if p.commandErr != nil {
		return nil, p.commandErr
	}
	return p.commands.Execute(ctx, p.tab, contracts.CommandRequest{Name: group, Args: args, Options: options}, allowCode)
}

// AgentAdvanced is the trusted SDK's convenience API. HTTP and MCP transports
// use RunCommand with their configured code policy.
func (p *Page) AgentAdvanced(ctx context.Context, group string, args []string, options map[string]string) (map[string]any, error) {
	return p.RunCommand(ctx, group, args, options, true)
}
