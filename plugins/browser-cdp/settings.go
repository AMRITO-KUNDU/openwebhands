package browser

// Settings that apply to the document after this one.

import (
	"context"
	"fmt"
	"strings"
)

func (t *CDPTab) AddInitScript(ctx context.Context, source string) error {
	if strings.TrimSpace(source) == "" {
		return fmt.Errorf("add init script: empty source")
	}
	if _, err := t.CallCDP(ctx, "Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": source}); err != nil {
		return fmt.Errorf("add init script: %w", err)
	}
	return nil
}

// SetExtraHTTPHeaders adds headers to every request the page makes.

func (t *CDPTab) SetExtraHTTPHeaders(ctx context.Context, headers map[string]string) error {
	wire := make(map[string]any, len(headers))
	for name, value := range headers {
		wire[name] = value
	}
	if _, err := t.CallCDP(ctx, "Network.setExtraHTTPHeaders", map[string]any{"headers": wire}); err != nil {
		return fmt.Errorf("set extra HTTP headers: %w", err)
	}
	return nil
}

// DragAndDrop drags one element onto another with real mouse events.
//
// A page that listens for pointer moves — a kanban board, a file tree, a slider —
// ignores synthetic drag events; it wants the mouse to travel. So this presses,
// moves in steps, and releases, which is also what a person does.
