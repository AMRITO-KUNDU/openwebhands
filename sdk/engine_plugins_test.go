package openwebhands

import (
	"context"
	"testing"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

type testDriver struct {
	contracts.Browser
	tab *testTab
}

func (d *testDriver) Launch(context.Context, contracts.LaunchConfig) error { return nil }
func (d *testDriver) NewTab(context.Context) (contracts.Tab, error)        { return d.tab, nil }
func (d *testDriver) Close(context.Context) error                          { return nil }

type testTab struct{ contracts.Tab }

func (*testTab) ID() string { return "fake" }
func (*testTab) CommandPlugins() []contracts.CommandPlugin {
	return []contracts.CommandPlugin{{Name: "evaluation", Commands: []contracts.CommandSpec{{Name: "eval", RequiresCode: true}}, Execute: func(context.Context, contracts.Tab, contracts.CommandRequest) (map[string]any, error) {
		return map[string]any{"provider": "original"}, nil
	}}}
}

type testPerception struct{}

func (testPerception) Snapshot(context.Context, contracts.Tab, contracts.SnapshotOptions) (contracts.Snapshot, error) {
	return contracts.Snapshot{Text: "new provider"}, nil
}
func (testPerception) AgentView(context.Context, contracts.Tab, bool, string) (contracts.Snapshot, error) {
	return contracts.Snapshot{Tree: []contracts.TreeNode{{Role: "heading", Name: "new provider"}}}, nil
}

type testReader struct{}

func (testReader) Read(context.Context, contracts.Tab, contracts.ReadOptions) (contracts.ReadResult, error) {
	return contracts.ReadResult{Text: "replacement reader"}, nil
}

type testActions struct{}

func (testActions) Run(context.Context, contracts.Tab, contracts.BoundTarget, contracts.Action) (string, error) {
	return "custom", nil
}
func (testActions) RunBound(context.Context, contracts.BoundTarget, contracts.BoundAction) error {
	return nil
}
func TestEnginePluginComposition(t *testing.T) {
	ctx := context.Background()
	driver := &testDriver{tab: &testTab{}}
	b, err := LaunchLocalBrowserWithPlugins(ctx, nil, EnginePlugins{
		NewBrowser: func() contracts.Browser { return driver }, Perception: testPerception{}, Actions: testActions{}, Reader: testReader{},
		Commands: []contracts.CommandPlugin{{Name: "evaluation", Commands: []contracts.CommandSpec{{Name: "eval", RequiresCode: true}}, Execute: func(context.Context, contracts.Tab, contracts.CommandRequest) (map[string]any, error) {
			return map[string]any{"provider": "replacement"}, nil
		}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close(ctx)
	p, err := b.activePage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := p.AgentSnapshot(ctx, nil)
	if err != nil || snap.FormattedTree != "heading: new provider" {
		t.Fatalf("perception %v %v", snap, err)
	}
	if read, err := p.ReadContent(ctx, contracts.ReadOptions{Format: "markdown"}); err != nil || read.Text != "replacement reader" {
		t.Fatalf("reader %v %v", read, err)
	}
	if _, err = p.RunCommand(ctx, "eval", nil, nil, false); err == nil {
		t.Fatal("policy downgrade")
	}
	result, err := p.RunCommand(ctx, "eval", nil, nil, true)
	if err != nil || result["provider"] != "replacement" {
		t.Fatalf("command %v %v", result, err)
	}
	if err = p.RunBoundAction(ctx, "node:fake", BoundAction{Op: "click"}); err != nil {
		t.Fatal(err)
	}
}
