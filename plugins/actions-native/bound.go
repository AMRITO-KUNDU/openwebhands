package actionsnative

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"strings"
)

func (Plugin) RunBound(ctx context.Context, loc contracts.BoundTarget, a contracts.BoundAction) error {
	switch strings.ToLower(a.Op) {
	case "click", "dblclick":
		btn := a.Button
		if btn == "" {
			btn = "left"
		}
		count := 1
		if strings.EqualFold(a.Op, "dblclick") {
			count = 2
		}
		return loc.Click(ctx, btn, count)
	case "focus":
		return loc.Focus(ctx)
	case "upload":
		values, err := parseActionValues(a.Values)
		if err != nil {
			return err
		}
		return loc.Upload(ctx, values)
	case "fill":
		return loc.Edit(ctx, a.Value, true)
	case "type":
		return loc.Edit(ctx, a.Value, false)
	case "press":
		return loc.Press(ctx, a.Value)
	case "hover":
		return loc.Hover(ctx)
	case "check":
		return loc.Check(ctx, true)
	case "uncheck":
		return loc.Check(ctx, false)
	case "scroll_to":
		return loc.ScrollIntoView(ctx)
	case "select":
		values, err := parseActionValues(a.Values)
		if err != nil {
			return err
		}
		if len(values) == 0 && a.Value != "" {
			values = []string{a.Value}
		}
		if len(values) == 0 {
			return fmt.Errorf("select: an option value is required (pass value, or values for several)")
		}
		switch a.By {
		case "value", "label":
			return loc.Select(ctx, values, a.By)
		case "", "auto":
			err = loc.Select(ctx, values, "value")
			if err != nil && strings.Contains(err.Error(), "option not found") {
				return loc.Select(ctx, values, "label")
			}
			return err
		default:
			return fmt.Errorf("invalid select strategy")
		}
	}
	return fmt.Errorf("unsupported op %q", a.Op)
}

func parseActionValues(raw json.RawMessage) ([]string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var one string
	if json.Unmarshal(raw, &one) == nil {
		return []string{one}, nil
	}
	var many []string
	if json.Unmarshal(raw, &many) == nil {
		return many, nil
	}
	return nil, fmt.Errorf("values must be a string or list of strings")
}
