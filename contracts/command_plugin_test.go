package contracts

import (
	"context"
	"testing"
)

func TestPluginReplacement(t *testing.T) {
	handler := func(value string) func(context.Context, Tab, CommandRequest) (map[string]any, error) {
		return func(context.Context, Tab, CommandRequest) (map[string]any, error) {
			return map[string]any{"value": value}, nil
		}
	}
	base := CommandPlugin{Name: "engine", Commands: []CommandSpec{{Name: "eval", RequiresCode: true}}, Execute: handler("a")}
	replace := base
	replace.Execute = handler("b")
	r, err := NewCommandRegistry([]CommandPlugin{base}, []CommandPlugin{replace})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = r.Execute(context.Background(), nil, CommandRequest{Name: "eval"}, false); err == nil {
		t.Fatal("policy failed")
	}
	out, err := r.Execute(context.Background(), nil, CommandRequest{Name: "eval"}, true)
	if err != nil || out["value"] != "b" {
		t.Fatalf("swap failed %v %v", out, err)
	}
	replace.Commands = []CommandSpec{{Name: "eval"}}
	if _, err = NewCommandRegistry([]CommandPlugin{base}, []CommandPlugin{replace}); err == nil {
		t.Fatal("policy downgrade")
	}
}
