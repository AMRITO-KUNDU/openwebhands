package openwebhands

import (
	"fmt"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	actionsnative "github.com/AMRITO-KUNDU/openwebhands/plugins/actions-native"
	cdp "github.com/AMRITO-KUNDU/openwebhands/plugins/browser-cdp"
	dommapper "github.com/AMRITO-KUNDU/openwebhands/plugins/mapper-dom"
	reader "github.com/AMRITO-KUNDU/openwebhands/plugins/reader-markdown"
	"github.com/AMRITO-KUNDU/openwebhands/plugins/visual"
)

// EnginePlugins is the composition root. All transports share the same SDK
// engine; replacing a component affects every transport using this engine.
// Plugins are compiled Go values, keeping the distributable one static binary.
type EnginePlugins struct {
	NewBrowser func() contracts.Browser
	Perception contracts.PerceptionPlugin
	Actions    ActionPlugin
	Visual     contracts.VisualPlugin
	Reader     contracts.ContentReader
	Commands   []contracts.CommandPlugin
}

type ActionPlugin = contracts.ActionPlugin

func DefaultEnginePlugins() EnginePlugins {
	return EnginePlugins{NewBrowser: func() contracts.Browser { return cdp.NewCDPBrowser("") }, Perception: dommapper.New(), Actions: actionsnative.Plugin{}, Visual: visual.Plugin{}, Reader: reader.Plugin{}}
}

func completeEnginePlugins(p EnginePlugins) EnginePlugins {
	defaults := DefaultEnginePlugins()
	if p.NewBrowser == nil {
		p.NewBrowser = defaults.NewBrowser
	}
	if p.Perception == nil {
		p.Perception = defaults.Perception
	}
	if p.Actions == nil {
		p.Actions = defaults.Actions
	}
	if p.Visual == nil {
		p.Visual = defaults.Visual
	}
	if p.Reader == nil {
		p.Reader = defaults.Reader
	}
	p.Commands = append([]contracts.CommandPlugin(nil), p.Commands...)
	return p
}
func newEngine(inner contracts.Browser, p EnginePlugins) (*Browser, error) {
	if inner == nil {
		return nil, fmt.Errorf("browser plugin returned nil")
	}
	p = completeEnginePlugins(p)
	return &Browser{inner: inner, snapshot: p.Perception, actions: p.Actions, visual: p.Visual, reader: p.Reader, commandOverrides: p.Commands, pages: map[string]*Page{}}, nil
}

// PluginInfo provides an honest inventory of the built-in compiled engine.
type PluginInfo struct {
	Name     string   `json:"name"`
	Provides []string `json:"provides"`
}

func BuiltinPlugins() []PluginInfo {
	out := []PluginInfo{{"browser-cdp", []string{"driver", "navigation", "tabs", "native actions"}}, {"mapper-dom", []string{"structured SDK perception", "native AX agent perception"}}, {"actions-native", []string{"legacy structured actions", "strict bound actions"}}, {"visual", []string{"capture", "pixel comparison"}}, {"reader-markdown", []string{"visible document text", "upstream HTML-to-Markdown"}}}
	for _, p := range (&cdp.CDPTab{}).CommandPlugins() {
		v := PluginInfo{Name: p.Name}
		for _, s := range p.Commands {
			v.Provides = append(v.Provides, s.Name)
		}
		out = append(out, v)
	}
	return out
}
