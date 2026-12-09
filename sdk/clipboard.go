package openwebhands

// The context clipboard: read, write, copy, cut, paste.

import (
	"context"
	"errors"
	"fmt"
	"openwebhands/contracts"
)

type BrowserClipboard struct {
	context *BrowserContext
}

// ClipboardOptions scopes a clipboard operation to one page.

type ClipboardOptions struct {
	Page *Page `json:"-"`
}

// ClipboardPasteOptions scopes a paste and picks its shortcut.

type ClipboardPasteOptions struct {
	Page     *Page  `json:"-"`
	Shortcut string `json:"shortcut,omitempty"`
}

// Clipboard returns the context clipboard.

func (c *BrowserContext) Clipboard() *BrowserClipboard {
	return &BrowserClipboard{context: c}
}

// ReadText reads the clipboard.

func (c *BrowserClipboard) ReadText(ctx context.Context, options *ClipboardOptions) (string, error) {
	page, err := c.page(ctx, options)
	if err != nil {
		return "", err
	}
	if granter, ok := page.tab.(interface{ GrantClipboard(context.Context) error }); ok {
		if err := granter.GrantClipboard(ctx); err != nil {
			return "", err
		}
	}
	evaluator, ok := page.tab.(contracts.PromiseEvaluator)
	if !ok {
		return "", errors.New("clipboard read: this driver cannot await a page promise")
	}
	text, err := evaluator.EvalAwait(ctx, `navigator.clipboard.readText()`)
	if err != nil {
		return "", fmt.Errorf("clipboard read: %w (Chrome refuses this on a page it does not consider focused; click into the page first)", err)
	}
	return text, nil
}

// WriteText puts text on the clipboard.
//
// The async clipboard comes first: with the permission granted it does not need a
// user gesture, which a headless page never has. execCommand("copy") is the
// fallback, and it needs the document focused, which is why it is second.

func (c *BrowserClipboard) WriteText(ctx context.Context, text string, options *ClipboardOptions) error {
	page, err := c.page(ctx, options)
	if err != nil {
		return err
	}
	if granter, ok := page.tab.(interface{ GrantClipboard(context.Context) error }); ok {
		_ = granter.GrantClipboard(ctx)
	}
	if evaluator, ok := page.tab.(contracts.PromiseEvaluator); ok {
		if _, err := evaluator.EvalAwait(ctx, fmt.Sprintf(`navigator.clipboard.writeText(%q)`, text)); err == nil {
			return nil
		}
	}

	js := fmt.Sprintf(`(() => {
		const el = document.createElement("textarea");
		el.value = %q;
		el.setAttribute("readonly", "");
		el.style.position = "fixed";
		el.style.opacity = "0";
		document.body.appendChild(el);
		el.select();
		let ok = false;
		try { ok = document.execCommand("copy"); } catch (e) { ok = false; }
		el.remove();
		return ok ? "ok" : "failed";
	})()`, text)
	out, err := page.tab.Eval(ctx, js)
	if err != nil {
		return fmt.Errorf("clipboard write: %w", err)
	}
	if out != "ok" {
		return errors.New("clipboard write: the browser refused the copy")
	}
	return nil
}

// Clear empties the clipboard.

func (c *BrowserClipboard) Clear(ctx context.Context, options *ClipboardOptions) error {
	return c.WriteText(ctx, "", options)
}

// Copy copies the current selection.

func (c *BrowserClipboard) Copy(ctx context.Context, options *ClipboardOptions) error {
	return c.selectionCommand(ctx, "copy", options)
}

// Cut cuts the current selection.

func (c *BrowserClipboard) Cut(ctx context.Context, options *ClipboardOptions) error {
	return c.selectionCommand(ctx, "cut", options)
}

// Paste inserts the clipboard at the caret in the focused element.
//
// Chrome will not accept a synthetic Control+V, so this is the paste a page sees
// when it happens: the clipboard text, inserted at the selection, with the input
// event the framework is listening for. The focused element must be an input, a
// textarea or something contenteditable.

func (c *BrowserClipboard) Paste(ctx context.Context, options *ClipboardPasteOptions) error {
	var target *Page
	if options != nil {
		target = options.Page
	}
	text, err := c.ReadText(ctx, &ClipboardOptions{Page: target})
	if err != nil {
		return err
	}
	page, err := c.page(ctx, &ClipboardOptions{Page: target})
	if err != nil {
		return err
	}
	js := fmt.Sprintf(`(() => {
		const el = document.activeElement;
		if (!el || el === document.body) return "no-focus";
		const text = %q;
		if (typeof el.value === "string") {
			const start = el.selectionStart === null || el.selectionStart === undefined ? el.value.length : el.selectionStart;
			const end = el.selectionEnd === null || el.selectionEnd === undefined ? start : el.selectionEnd;
			el.value = el.value.slice(0, start) + text + el.value.slice(end);
			el.selectionStart = el.selectionEnd = start + text.length;
			el.dispatchEvent(new Event("input", { bubbles: true }));
			return "ok";
		}
		if (el.isContentEditable) {
			const ok = document.execCommand("insertText", false, text);
			return ok ? "ok" : "refused";
		}
		return "no-focus";
	})()`, text)
	out, err := page.tab.Eval(ctx, js)
	if err != nil {
		return fmt.Errorf("clipboard paste: %w", err)
	}
	switch out {
	case "ok":
		return nil
	case "no-focus":
		return errors.New("clipboard paste: focus an input, textarea or editable element first")
	default:
		return errors.New("clipboard paste: the browser refused the insertion")
	}
}

func (c *BrowserClipboard) selectionCommand(ctx context.Context, command string, options *ClipboardOptions) error {
	page, err := c.page(ctx, options)
	if err != nil {
		return err
	}
	js := fmt.Sprintf(`(() => {
		try { return document.execCommand(%q) ? "ok" : "failed"; } catch (e) { return "failed"; }
	})()`, command)
	out, err := page.tab.Eval(ctx, js)
	if err != nil {
		return fmt.Errorf("clipboard %s: %w", command, err)
	}
	if out != "ok" {
		return fmt.Errorf("clipboard %s: nothing was selected, or the browser refused", command)
	}
	return nil
}

func (c *BrowserClipboard) page(ctx context.Context, options *ClipboardOptions) (*Page, error) {
	if c == nil || c.context == nil || c.context.browser == nil {
		return nil, errors.New("clipboard: no browser")
	}
	if options != nil && options.Page != nil {
		return options.Page, nil
	}
	return c.context.browser.activePage(ctx)
}
