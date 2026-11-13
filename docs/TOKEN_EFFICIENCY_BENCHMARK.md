# End-to-End Token Efficiency Benchmark Report

> **Article XI ("Evidence over claims"):** *A browser framework is only as good as its measured success on real sites. Publish numbers with the conditions and limitations that produced them.*
>
> **Article V ("Cheap by default"):** *Never pay for the whole page twice. Actions return only the delta; reads are capped and pageable.*

---

## Executive Summary

In multi-turn agent workflows, standard browser drivers (Playwright MCP, raw CDP, and scraping libraries) re-serialize and dump the entire DOM or the full unpruned accessibility tree into the model's context window on every turn. 

On complex web pages and multi-step tasks, this causes rapid context-window bloat, degrades model attention, and drives up token costs exponentially.

**OpenWebHands solves this by returning deltas:**
1. **Initial Perception (`browser_look`)**: Produces a compact, structured accessibility outline of actionable elements with stable handles.
2. **Action Feedback (`browser_fill`, `browser_click`)**: Returns **only the mutation delta** (what appeared, disappeared, or changed state) rather than re-transmitting the entire page.
3. **Action Batching (`browser_act`)**: Enables multiple consecutive steps in a single RPC round-trip.

### Key Measured Results (Exact `cl100k_base` Tokens)

| Metric | OpenWebHands | Playwright MCP (Full Tree) | Raw CDP (DOM outerHTML) | OpenWebHands Savings |
| :--- | :---: | :---: | :---: | :---: |
| **Total Benchmark Tokens** | **482** | 1,226 | 4,081 | **60.7% vs Playwright MCP**<br>**88.2% vs Raw CDP** |
| **Multi-Step Checkout Wizard (4 steps)** | **86** | 376 | 1,792 | **77.1% cheaper vs PW**<br>**95.2% cheaper vs CDP** |
| **Step 4 Mutation Action (Place Order)** | **1** | 72 | 450 | **98.6% cheaper vs PW** |
| **Dynamic Mutation (Shuffle Re-render)** | **1** | 85 | 292 | **98.8% cheaper vs PW** |

---

## Detailed Turn-by-Turn Breakdown

### 1. Multi-Step Checkout Wizard (`wizard.html`)
Simulates a multi-step user journey: Step 1 Delivery -> Step 2 Payment -> Step 3 Review -> Place Order.

| Step | Action Taken | OpenWebHands | Playwright MCP | Raw CDP | OWH Savings vs PW |
| :--- | :--- | :---: | :---: | :---: | :---: |
| **Step 1** | Initial `browser_look` | 56 tokens | 74 tokens | 445 tokens | 24.3% |
| **Step 2** | Fill address + click Next | **18 tokens** | 117 tokens | 445 tokens | **84.6%** |
| **Step 3** | Fill card + click Next | **11 tokens** | 113 tokens | 452 tokens | **90.3%** |
| **Step 4** | Click Place order (Mutation) | **1 token** | 72 tokens | 450 tokens | **98.6%** |
| **Total** | **4 Steps Completed** | **86 tokens** | **376 tokens** | **1,792 tokens** | **77.1%** |

*Note: On Turn 4, Playwright MCP re-dumps the entire 72-token tree and Raw CDP re-dumps 450 tokens of HTML. OpenWebHands returns a 1-token confirmation delta (`ok`).*

---

### 2. Authentication & Form Login (`login.html`)
Simulates opening a login form, typing credentials, submitting, and inspecting the resulting authenticated state.

| Step | Action Taken | OpenWebHands | Playwright MCP | Raw CDP | OWH Savings vs PW |
| :--- | :--- | :---: | :---: | :---: | :---: |
| **Step 1** | Navigate & Initial Look | 69 tokens | 77 tokens | 221 tokens | 10.4% |
| **Step 2** | Fill Email + Pass + Sign In | **9 tokens** | 140 tokens | 219 tokens | **93.6%** |
| **Step 3** | Post-login Verification | 63 tokens | 77 tokens | 219 tokens | 18.2% |
| **Total** | **3 Steps Completed** | **141 tokens** | **294 tokens** | **659 tokens** | **52.0%** |

---

### 3. Dynamic Re-render & DOM Mutation (`rerender.html`)
Simulates a client-side JavaScript app re-rendering its DOM hierarchy upon user interaction.

| Step | Action Taken | OpenWebHands | Playwright MCP | Raw CDP | OWH Savings vs PW |
| :--- | :--- | :---: | :---: | :---: | :---: |
| **Step 1** | Initial Page Look | 57 tokens | 85 tokens | 288 tokens | 32.9% |
| **Step 2** | Click "Shuffle" (Trigger re-render) | **1 token** | 85 tokens | 292 tokens | **98.8%** |
| **Step 3** | Inspect Updated Dashboard | 57 tokens | 85 tokens | 292 tokens | 32.9% |
| **Total** | **3 Steps Completed** | **115 tokens** | **255 tokens** | **872 tokens** | **54.9%** |

---

### 4. Multilingual Form Controls (`multilingual.html`)
Tests native Unicode and non-Latin character resolution (Japanese Kanji/Kana + emoji: `お名前`, `山田花子 🏠`, `次へ`).

| Step | Action Taken | OpenWebHands | Playwright MCP | Raw CDP | OWH Savings vs PW |
| :--- | :--- | :---: | :---: | :---: | :---: |
| **Step 1** | Initial Look | 93 tokens | 92 tokens | 379 tokens | -1.1% |
| **Step 2** | Fill Unicode name + click Next | **47 tokens** | 209 tokens | 379 tokens | **77.5%** |
| **Total** | **2 Steps Completed** | **140 tokens** | **301 tokens** | **758 tokens** | **53.5%** |

---

## Inspiration from OpenCode Browse

Like **OpenCode Browse**, OpenWebHands recognizes that the best browser for an AI coding agent is **the human's real browser**:

1. **Attach to Existing Browser (`--remote`)**:
   Instead of launching a sterile, logged-out sandbox, OpenWebHands can attach to Chrome, Brave, Edge, or Arc with your existing cookies and sessions intact:
   ```bash
   # Launch Chrome with remote debugging:
   chrome.exe --remote-debugging-port=9222
   # OpenWebHands automatically binds to ws://127.0.0.1:9222
   ```
2. **Session Persistence (Article XII)**:
   Cookies and storage state save and restore via `browser_storage_save` / `browser_storage_load`, avoiding repetitive logins.
3. **Human-in-the-Loop Safe Handover**:
   When an agent encounters a CAPTCHA, 2FA prompt, or sensitive payment step, `browser_ask` or `browser_pause` yields control back to the human operator before resuming.

---

## Reproducing These Results

The benchmark harness is self-contained and reproducible with zero cloud dependencies:

```bash
# 1. Build openwebhands
go build -o openwebhands ./apps/cli

# 2. Run the token benchmark
python scripts/token_benchmark.py
```

The script serves local fixture pages from `fixtures/`, invokes the engine over stdio MCP, queries exact `cl100k_base` token counts, and outputs `docs/TOKEN_BENCHMARK_RESULTS.json`.
