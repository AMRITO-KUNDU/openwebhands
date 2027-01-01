package openwebhands

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Code mode: one script for the case a sequence of clicks cannot express.
//
// Clicking by id is the right default — it is small, it is reviewable, and it
// cannot do anything the page does not offer. Some work is not that shape: walk a
// table and total a column, page through results until a row appears, pull the
// JSON out of a script tag. For those, a script is the honest tool.
//
// What it is not: Playwright. The script runs inside the page, so it can do
// everything a page script can and nothing a browser can. Clicks it makes are DOM
// events, not trusted input — a page that only listens for real pointer events
// needs the locator tools instead. And it cannot navigate: a document that
// navigates is gone, taking the script with it, so page.goto refuses and says so.

// MaxRunValueBytes is the largest JSON a run may return, the same cap Client
// applies and with the same message.
const MaxRunValueBytes = 10 << 20

// RunCodeOptions configures one code-mode run.
type RunCodeOptions struct {
	// TimeoutMS bounds each script execution in milliseconds (default 20,000).
	// The caller context bounds the whole operation, including browser startup.
	TimeoutMS int
}

// RunCodeResult is what a run produced.
type RunCodeResult struct {
	// Value is whatever the script returned, decoded from JSON. Null when the
	// script returned nothing.
	Value any
	// Logs are the console lines the script wrote while it ran.
	Logs []string
}

// RunCode runs a script against a Playwright-shaped page object and returns what
// it produced.
//
// The script body is the inside of an async function, with `page` in scope:
//
//	const rows = await page.locator("table tbody tr").count();
//	let total = 0;
//	for (let i = 0; i < rows; i++) {
//	  const cell = page.locator("table tbody tr").nth(i).locator("td").nth(1);
//	  total += Number((await cell.textContent()).replace(/[^0-9.]/g, ""));
//	}
//	return { rows, total };
func (p *Page) RunCode(ctx context.Context, script string, options *RunCodeOptions) (*RunCodeResult, error) {
	if strings.TrimSpace(script) == "" {
		return nil, fmt.Errorf("run code: the script is empty")
	}
	// The script's execution budget must not be spent creating the browser.
	// Native launch and page attachment can be slow on a cold machine. Keep
	// that separate, bounded by the caller's context, without extending the
	// script-execution timeout or replaying an action whose outcome is unknown.
	startup, ready := context.WithTimeout(ctx, 45*time.Second)
	err := p.tab.Ensure(startup)
	ready()
	if err != nil {
		return nil, fmt.Errorf("run code: browser/page not ready: %w", err)
	}
	// A script may open a page. It cannot survive the navigation, so the first
	// goto is handed back here: we navigate, then re-run the script with the goto
	// already done. That is safe by construction — the shim refuses a goto after
	// any other action — and it is what makes a three-tool surface able to start
	// anywhere.
	done := false
	for attempt := 0; attempt < 3; attempt++ {
		result, navigate, err := p.runCodeOnce(ctx, script, options, done)
		if err != nil {
			return nil, err
		}
		if navigate == "" {
			return result, nil
		}
		if _, err := p.Goto(ctx, navigate, nil); err != nil {
			return nil, fmt.Errorf("run code: page.goto %s: %w", navigate, err)
		}
		done = true
	}
	return nil, fmt.Errorf("run code: the script navigated more than twice; do the rest with the goto tool")
}

func (p *Page) runCodeOnce(ctx context.Context, script string, options *RunCodeOptions, gotoDone bool) (*RunCodeResult, string, error) {
	timeout := 20 * time.Second
	if options != nil && options.TimeoutMS > 0 {
		timeout = time.Duration(options.TimeoutMS) * time.Millisecond
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	js := fmt.Sprintf(`async () => {
		const logs = [];
		const log = (...args) => logs.push(args.map((a) => {
			try { return typeof a === "string" ? a : JSON.stringify(a); } catch (e) { return String(a); }
		}).join(" "));
		const norm = (s) => (s || "").replace(/[\u200B\u00AD]/g, "").replace(/\s+/g, " ").trim();
		const textOf = (el) => norm(el.innerText || el.textContent || "");
		const root = () => document;

		const all = (selector, scope) => {
			const from = scope || root();
			if (selector.charAt(0) === "/") {
				const out = [];
				const result = document.evaluate(selector, from, null, XPathResult.ORDERED_NODE_SNAPSHOT_TYPE, null);
				for (let i = 0; i < result.snapshotLength; i++) out.push(result.snapshotItem(i));
				return out;
			}
			const out = [];
			const walk = (node) => {
				if (!node.querySelectorAll) return;
				for (const el of node.querySelectorAll(selector)) out.push(el);
				for (const el of node.querySelectorAll("*")) if (el.shadowRoot) walk(el.shadowRoot);
			};
			walk(from);
			return out;
		};

		const fire = (el, type, init) => el.dispatchEvent(new Event(type, Object.assign({ bubbles: true }, init || {})));
		// A goto is only safe to re-run the script after if nothing has happened
		// yet; this flag is what makes that true rather than hoped for.
		let acted = false;
		const markActed = () => { acted = true; };

		const makeLocator = (selector, index, parent) => {
			const matches = () => {
				const scope = parent ? parent() : null;
				if (parent && !scope) return [];
				return all(selector, scope);
			};
			const pick = () => {
				const found = matches();
				if (index !== undefined && index !== null) return found[index] || null;
				return found[0] || null;
			};
			const need = () => {
				const el = pick();
				if (!el) throw new Error("no element matches " + JSON.stringify(selector));
				return el;
			};
			const api = {
				selector: selector,
				count: async () => matches().length,
				nth: (i) => makeLocator(selector, i, parent),
				first: () => makeLocator(selector, 0, parent),
				last: () => { const n = matches().length; return makeLocator(selector, n ? n - 1 : 0, parent); },
				locator: (sub) => makeLocator(sub, undefined, pick),
				click: async () => { markActed(); need().click(); },
				fill: async (value) => {
					markActed();
					const el = need();
					el.focus();
					el.value = value;
					fire(el, "input");
					fire(el, "change");
				},
				type: async (value) => {
					markActed();
					const el = need();
					el.focus();
					el.value = (el.value || "") + value;
					fire(el, "input");
					fire(el, "change");
				},
				press: async (key) => {
					markActed();
					const el = need();
					el.focus();
					el.dispatchEvent(new KeyboardEvent("keydown", { key: key, bubbles: true }));
					el.dispatchEvent(new KeyboardEvent("keyup", { key: key, bubbles: true }));
				},
				hover: async () => { markActed(); fire(need(), "mouseover"); },
				check: async () => { markActed(); const el = need(); if (!el.checked) el.click(); },
				uncheck: async () => { markActed(); const el = need(); if (el.checked) el.click(); },
				selectOption: async (values) => {
					markActed();
					const el = need();
					const wanted = Array.isArray(values) ? values : [values];
					for (const option of el.options) {
						option.selected = wanted.includes(option.value) || wanted.includes(norm(option.textContent));
					}
					fire(el, "change");
				},
				textContent: async () => { const el = need(); return el.textContent || ""; },
				innerText: async () => textOf(need()),
				innerHTML: async () => need().innerHTML,
				inputValue: async () => { const el = need(); return typeof el.value === "string" ? el.value : ""; },
				isVisible: async () => {
					const el = pick();
					if (!el) return false;
					const rects = el.getClientRects();
					const style = getComputedStyle(el);
					return rects.length > 0 && style.visibility !== "hidden" && style.display !== "none";
				},
				scrollIntoViewIfNeeded: async () => { need().scrollIntoView({ block: "center" }); },
				waitFor: async (options) => {
					const deadline = Date.now() + ((options && options.timeout) || 30000);
					while (Date.now() < deadline) {
						if (pick()) return;
						await new Promise((r) => setTimeout(r, 50));
					}
					throw new Error("timed out waiting for " + JSON.stringify(selector));
				}
			};
			return api;
		};

		const page = {
			url: () => location.href,
			title: () => document.title,
			content: () => document.documentElement.outerHTML,
			evaluate: async (fn, arg) => (typeof fn === "function" ? fn(arg) : eval(fn)),
			locator: (selector) => makeLocator(selector),
			click: async (selector) => makeLocator(selector).click(),
			fill: async (selector, value) => makeLocator(selector).fill(value),
			type: async (selector, value) => makeLocator(selector).type(value),
			press: async (selector, key) => makeLocator(selector).press(key),
			hover: async (selector) => makeLocator(selector).hover(),
			textContent: async (selector) => makeLocator(selector).textContent(),
			innerText: async (selector) => makeLocator(selector).innerText(),
			inputValue: async (selector) => makeLocator(selector).inputValue(),
			isVisible: async (selector) => makeLocator(selector).isVisible(),
			waitForSelector: async (selector, options) => makeLocator(selector).waitFor(options),
			waitForTimeout: async (ms) => new Promise((r) => setTimeout(r, ms)),
			waitForFunction: async (expression, options) => {
				const deadline = Date.now() + ((options && options.timeout) || 30000);
				while (Date.now() < deadline) {
					if (eval(expression)) return;
					await new Promise((r) => setTimeout(r, 50));
				}
				throw new Error("timed out waiting for the condition");
			},
			goto: async (url) => {
				if (gotoDone) return; // the navigation already happened; carry on
				if (acted) {
					throw new Error("page.goto must come before any other action in a script: the script is re-run from the top after navigating");
				}
				const marker = new Error("navigate");
				marker.__owhNavigate = String(url);
				throw marker;
			},
			reload: () => { throw new Error("page.reload is not available inside a script"); }
		};

		console.log = (...args) => log(...args);
		console.error = (...args) => log("error:", ...args);
		console.warn = (...args) => log("warn:", ...args);

		try {
			const fn = new Function("page", "context", "browser", %s);
			const value = await fn(page, { pages: () => [page] }, {});
			return JSON.stringify({ ok: true, value: value === undefined ? null : value, logs: logs });
		} catch (error) {
			if (error && error.__owhNavigate) {
				return JSON.stringify({ ok: false, navigate: error.__owhNavigate, logs: logs });
			}
			return JSON.stringify({ ok: false, error: String(error && error.message ? error.message : error), logs: logs });
		}
	}`, "`\"use strict\"; return (async () => {"+script+"})();`")

	// The shim closes over gotoDone, so it has to live in the shim's scope. This
	// template has one placeholder, so it is spliced in rather than formatted.
	js = strings.Replace(js, "const logs = [];", fmt.Sprintf("const gotoDone = %t;\n\t\tconst logs = [];", gotoDone), 1)

	raw, err := p.tab.Eval(ctx, js)
	if err != nil {
		if ctx.Err() != nil {
			return nil, "", fmt.Errorf("run code: timed out after %s — a script that never returns can leave the page busy; reload it if the tab stops responding", timeout)
		}
		return nil, "", fmt.Errorf("run code: %w", err)
	}
	if len(raw) > MaxRunValueBytes {
		return nil, "", fmt.Errorf("A run can return at most 10 MB of JSON; return less data.")
	}

	var envelope struct {
		OK       bool     `json:"ok"`
		Value    any      `json:"value"`
		Logs     []string `json:"logs"`
		Error    string   `json:"error"`
		Navigate string   `json:"navigate"`
	}
	if err := json.Unmarshal([]byte(raw), &envelope); err != nil {
		return nil, "", fmt.Errorf("run code: the script's result is not JSON: %w", err)
	}
	if envelope.Navigate != "" {
		return nil, envelope.Navigate, nil
	}
	if !envelope.OK {
		return nil, "", fmt.Errorf("run code: %s", envelope.Error)
	}
	return &RunCodeResult{Value: envelope.Value, Logs: envelope.Logs}, "", nil
}
