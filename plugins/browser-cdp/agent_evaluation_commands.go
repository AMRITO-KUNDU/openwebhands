package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/go-rod/rod"
	"time"
)

func (t *CDPTab) advancedEvaluation(ctx context.Context, group string, args []string, options map[string]string) (map[string]any, error) {
	call := newNativeCommand(t, ctx).call
	invalid := newNativeCommand(t, ctx).invalid
	switch group {
	case "eval", "wait-fn":
		if len(args) != 1 {
			return invalid(group + " <javascript>")
		}
		evaluate := func() (any, error) {
			if len(t.agentFrameChain) > 0 {
				frame, e := t.agentPage(ctx)
				if e != nil {
					return nil, e
				}
				res, e := frame.Evaluate(rod.Eval(`async (source)=>await (0,eval)(source)`, args[0]).ByPromise())
				if e != nil {
					return nil, e
				}
				if res == nil {
					return nil, nil
				}
				return res.Value.Val(), nil
			}
			raw, e := call("Runtime.evaluate", map[string]any{"expression": args[0], "awaitPromise": true, "returnByValue": true})
			if e != nil {
				return nil, e
			}
			var response struct {
				Result struct {
					Value          any    `json:"value"`
					Type           string `json:"type"`
					Unserializable string `json:"unserializableValue"`
				} `json:"result"`
				Exception *struct {
					Text      string `json:"text"`
					Exception *struct {
						Description string `json:"description"`
					} `json:"exception"`
				} `json:"exceptionDetails"`
			}
			if e = json.Unmarshal(raw, &response); e != nil {
				return nil, e
			}
			if response.Exception != nil {
				message := response.Exception.Text
				if response.Exception.Exception != nil && response.Exception.Exception.Description != "" {
					message = response.Exception.Exception.Description
				}
				return nil, fmt.Errorf("evaluation failed: %s", message)
			}
			if response.Result.Unserializable != "" {
				return unserializableEvaluation(response.Result.Unserializable), nil
			}
			if response.Result.Type == "undefined" {
				return unserializableEvaluation("undefined"), nil
			}
			return response.Result.Value, nil
		}
		if group == "eval" {
			v, e := evaluate()
			if token, ok := v.(unserializableEvaluation); ok {
				return map[string]any{"result": nil, "unserializable": string(token)}, e
			}
			return map[string]any{"result": v}, e
		}
		timer := time.NewTicker(100 * time.Millisecond)
		defer timer.Stop()
		for {
			v, e := evaluate()
			if e != nil {
				return nil, e
			}
			truth := true
			switch x := v.(type) {
			case nil:
				truth = false
			case unserializableEvaluation:
				truth = x != "undefined" && x != "NaN" && x != "-0" && x != "0n"
			case bool:
				truth = x
			case float64:
				truth = x != 0
			case string:
				truth = x != ""
			}
			if truth {
				return map[string]any{"completed": 1}, nil
			}
			select {
			case <-ctx.Done():
				return nil, fmt.Errorf("timed out waiting for function")
			case <-timer.C:
			}
		}

	case "wait-load":
		if len(args) != 1 {
			return invalid("wait --load load|domcontentloaded")
		}
		condition := "document.readyState === 'complete'"
		if args[0] == "domcontentloaded" {
			condition = "document.readyState !== 'loading'"
		} else if args[0] != "load" {
			return invalid("wait --load load|domcontentloaded")
		}
		return map[string]any{"completed": 1}, t.WaitFor(ctx, condition, 0)

	default:
		return nil, fmt.Errorf("unsupported evaluation command %q", group)
	}
}

type unserializableEvaluation string
