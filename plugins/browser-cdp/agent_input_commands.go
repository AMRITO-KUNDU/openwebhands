package browser

import (
	"context"
	"fmt"
	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"strings"
)

func (t *CDPTab) advancedInput(ctx context.Context, group string, args []string, options map[string]string) (map[string]any, error) {
	call := newNativeCommand(t, ctx).call
	done := newNativeCommand(t, ctx).done
	invalid := newNativeCommand(t, ctx).invalid
	number := newNativeCommand(t, ctx).number
	switch group {
	case "mouse":
		if len(args) == 0 {
			return invalid("mouse move|down|up|wheel")
		}
		switch args[0] {
		case "move":
			if len(args) != 3 {
				return invalid("mouse move <x> <y>")
			}
			x, e := number(args[1])
			y, e2 := number(args[2])
			if e != nil || e2 != nil || x < 0 || y < 0 {
				return invalid("mouse move <x> <y>")
			}
			if _, e = call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": x, "y": y, "buttons": t.agentMouseButtons, "modifiers": t.agentModifiers}); e != nil {
				return nil, e
			}
			t.agentMouseX = x
			t.agentMouseY = y
			return map[string]any{"completed": 1}, nil
		case "down", "up":
			if len(args) > 2 {
				return invalid("mouse down|up [left|right|middle]")
			}
			btn := "left"
			if len(args) == 2 {
				btn = args[1]
			}
			bits := map[string]int{"left": 1, "right": 2, "middle": 4}
			bit, ok := bits[btn]
			if !ok {
				return invalid("mouse down|up [left|right|middle]")
			}
			kind := "mousePressed"
			buttons := t.agentMouseButtons | bit
			if args[0] == "up" {
				kind = "mouseReleased"
				buttons = t.agentMouseButtons &^ bit
			}
			if _, e := call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": t.agentMouseX, "y": t.agentMouseY, "button": btn, "buttons": buttons, "clickCount": 1, "modifiers": t.agentModifiers}); e != nil {
				return nil, e
			}
			t.agentMouseButtons = buttons
			return map[string]any{"completed": 1}, nil
		case "wheel":
			if len(args) < 2 || len(args) > 3 {
				return invalid("mouse wheel <dy> [dx]")
			}
			dy, e := number(args[1])
			dx := 0.0
			if len(args) == 3 {
				var e2 error
				dx, e2 = number(args[2])
				if e2 != nil {
					return nil, e2
				}
			}
			if e != nil {
				return nil, e
			}
			return done("Input.dispatchMouseEvent", map[string]any{"type": "mouseWheel", "x": t.agentMouseX, "y": t.agentMouseY, "deltaX": dx, "deltaY": dy, "buttons": t.agentMouseButtons, "modifiers": t.agentModifiers})
		default:
			return invalid("mouse move|down|up|wheel")
		}

	case "keydown", "keyup":
		if len(args) != 1 {
			return invalid(group + " <key>")
		}
		key, code, vk, txt, ok := resolveKey(args[0])
		modifier := 0
		switch strings.ToLower(args[0]) {
		case "control", "ctrl":
			modifier = modCtrl
		case "shift":
			modifier = modShift
		case "alt":
			modifier = modAlt
		case "meta", "cmd":
			modifier = modMeta
		}
		if modifier != 0 {
			key = modifierKey(modifier)
			code = key + "Left"
			vk = modifierVK(modifier)
			txt = ""
			ok = true
		}
		if !ok {
			return nil, fmt.Errorf("unknown key %q", args[0])
		}
		mods := t.agentModifiers | modifier
		kind := "keyDown"
		if group == "keyup" {
			mods = t.agentModifiers &^ modifier
			kind = "keyUp"
			txt = ""
		}
		if mods&(modCtrl|modAlt|modMeta) != 0 {
			txt = ""
		}
		if _, e := call("Input.dispatchKeyEvent", map[string]any{"type": kind, "key": key, "code": code, "windowsVirtualKeyCode": vk, "text": txt, "modifiers": mods}); e != nil {
			return nil, e
		}
		t.agentModifiers = mods
		return map[string]any{"completed": 1}, nil

	case "highlight":
		if len(args) != 1 {
			return invalid("highlight <bound target>")
		}
		// Overlay is native; it does not mutate the DOM or make the target visible.
		return map[string]any{"completed": 1}, t.ActLight(ctx, args[0], func(el contracts.Actable) error {
			a, ok := el.(actable)
			if !ok {
				return fmt.Errorf("target is not CDP element")
			}
			if _, e := call("DOM.enable", map[string]any{}); e != nil {
				return e
			}
			if _, e := call("Overlay.enable", map[string]any{}); e != nil {
				return e
			}
			_, err := call("Overlay.highlightNode", map[string]any{"objectId": a.el.Object.ObjectID, "highlightConfig": map[string]any{"showInfo": true, "contentColor": map[string]any{"r": 0, "g": 160, "b": 255, "a": 0.35}, "borderColor": map[string]any{"r": 0, "g": 100, "b": 255, "a": 1}}})
			return err
		})
	default:
		return nil, fmt.Errorf("unsupported input command %q", group)
	}
}
