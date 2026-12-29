package contracts

import (
	"context"
	"encoding/json"
)

// BoundAction is independent of any particular transport or browser.
type BoundAction struct {
	Op, Value, By, Button string
	Values                json.RawMessage
}

// BoundTarget is a strict, resolved target; a plugin never retargets selectors.
type BoundTarget interface {
	Click(context.Context, string, int) error
	Focus(context.Context) error
	Upload(context.Context, []string) error
	Edit(context.Context, string, bool) error
	Press(context.Context, string) error
	Hover(context.Context) error
	Check(context.Context, bool) error
	ScrollIntoView(context.Context) error
	Select(context.Context, []string, string) error
}

type ActionPlugin interface {
	Run(context.Context, Tab, BoundTarget, Action) (string, error)
	RunBound(context.Context, BoundTarget, BoundAction) error
}
