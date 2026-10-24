# Their agent stack, and how I read it

*Two things you asked for: what browser-use's agent systems actually are, and how I was working
when I found them. The second one matters more than it sounds, because the method is repeatable.*

---

## Part 1: how I was working

You asked me to be the harness. Here is the honest account of what that meant in practice, because
the technique is the reusable part.

### What I had, and what I did not

**Not connected:** browser-use. There is no connector for it and there never was.
**Connected, eventually:** Browserbase — but only after you clicked Enable, and only from the turn
after that.
**Connected the whole time:** Firecrawl, whose `interact` tool opens a **real remote Chrome with a
CDP endpoint and a live-view URL.**

So for most of this work I was not using either rival's product. **I was using a browser I could
drive, and reading the rivals as pages.** That is the same position their own users are in.

### The method, in five steps

**1. Map before reading.** Firecrawl's `map` enumerates every URL under a site without fetching
content. I mapped both docs sites and got **247 URLs for Browserbase, 269 for browser-use** — for
almost nothing. Then I could pick targets instead of guessing, and I could see what they document
and, by absence, what they do not.

**2. Read the pages that describe behaviour, not the ones that describe features.** The landing page
tells you what they sell. The **API reference tells you what the machine actually does** — the
fields, the defaults, the enums. `thinking-levels` gave me a table of per-model allow-lists; the
pricing page gave me a funnel.

**3. Create a real session and read the response.** This is the step that changed the most.
Browserbase's `CREATE_SESSION` returned **one object containing the entire architecture** — region,
project, keep-alive, proxy metering, expiry, two control protocols. I did not have to infer any of
it. **Ten fields answered eight questions.**

**4. Read the credentials and the expiry.** The debug URLs carried a JWT with an `expiresIn`. The
connect URL carried a signing key as a query parameter. **How a product authenticates tells you how
it is built**, and it is usually visible in one response.

**5. Release before it expires, and say what it cost.** Their own tool documents
`RELEASE_SESSION` as a way to stop paying. I used 21 seconds of a 120-second session. **A harness
that forgets to release is a harness that costs six times what it should**, and that is worth
knowing as a fact about the product, not just about me.

### And the thing I got wrong twice

**I claimed a finding before reading the second file.** I said browser-use's `login.py` admits
persistence does not work. Then I read `scheduler.py` and found it runs **headless with the same
profile** — so the two files disagree with *each other*, not just with the README. I had the
direction right and the specifics wrong, and I published before checking.

**That is the failure mode of this kind of work.** Reading a page tells you what one page says.
Reading the inventory tells you what exists. Only reading the whole set tells you what is true.

---

## Part 2: browser-use's agent systems, catalogued

Their cloud API is organised as `agent / tasks / skills / sessions / workspaces / wallets`. The
agent half is what you were pointing at, and there are **six systems** in it.

### 1. Thinking levels — a provider-neutral abstraction with a per-model allow-list

Two generations, and the second is the interesting one.

**V2 and V3** take a neutral field:

```
thinkingLevel:  disabled | low | medium | high
```

**V4 forwards an allow-listed `modelParams` object to the provider**, so field names differ per
family:

| model family | path | values |
|---|---|---|
| `gpt-6-luna`, `gpt-6-sol` | `reasoning.effort` | `none low medium high xhigh max` |
| `claude-opus-5`, `claude-sonnet-5` | `output_config.effort` | `low … max` |
| Claude, separately | `thinking.type` | `adaptive`, `disabled` |
| Claude, separately again | `thinking.display` | `omitted`, `summarized` |
| `gemini-3.6-flash` | `thinkingConfig.thinkingLevel` | `minimal low medium high` |
| `deepseek-v4.1-flash` | `thinking.type` + `reasoning_effort` | two different enums |
| several GPT models | `service_tier` | `default`, `fast`, `priority` |

**This is the most sophisticated thing in either company's stack, and it is not about browsers at
all.** They have built a **portable reasoning-control layer**: one neutral field for the common case,
and a validated passthrough to native provider parameters for the cases that need it, with an
allow-list so a bad value cannot reach the provider.

**The pattern is worth stealing even though the feature is not ours.** *A neutral field for the
common case, a validated escape hatch for the rest* is the right shape for any abstraction over
several providers — and we have exactly that problem with browsers, where CDP, WebDriver and a
future engine all disagree about names.

### 2. Human-in-the-loop — a checkpoint, a live view, and a reattached run

Their own words: *"Use a human checkpoint for approvals, authentication, payments, or review."*

```python
run = client.runs.create("Open the login page and stop for human review", keep_alive=900)
ready = client.runs.wait_for_event(run.id, "browser.ready")
client.runs.wait_for_completion(run.id)
print(ready.data["live_view_url"])          # hand this to a person
input("Press Enter after finishing the human step...")
next_run = client.runs.create("Continue from the current page")   # reattaches
```

Four decisions in five lines:

- **`keep_alive=900`** — the browser is held for **fifteen minutes** while a human works. That is a
  long time, and it is why their keep-alive exists as a product.
- **The run stops.** The agent does not wait; it ends, and a **new run** continues.
- **The human gets a `live_view_url`** — a real browser they can touch, not a screenshot.
- **`browser.reattached`** is an event they explicitly emit, so a client can tell the difference
  between resuming and starting fresh.

### 3. Structured output — two fields, both populated

Pass a JSON Schema as `output_schema`. On completion:

```
run.output   →  the parsed JSON, validated against the schema
run.result   →  the text answer, still there
```

**Both, not either.** That is a better decision than it looks: the JSON is for the program and the
text is for the person, and throwing the prose away once you have parsed the JSON loses the
explanation of what the agent did.

### 4. MCP — remote HTTP, with a stdio bridge only where it is needed

```
https://api.browser-use.com/v3/mcp
Authorization: Bearer YOUR_API_KEY

claude mcp add -t http -H "Authorization: Bearer …" browser-use https://api.browser-use.com/v3/mcp
```

**Remote HTTP as the primary transport**, with a Node.js stdio bridge for Claude Desktop only,
because Desktop's config file cannot express a remote connector. Their note on why the header has no
spaces — *"Claude Desktop on Windows does not escape spaces in `args`"* — is the kind of thing you
only write down after being bitten.

### 5. Skills, with a marketplace and a lifecycle

From the API inventory, twelve endpoints on `skills`:

```
create-skill   clone-skill    execute-skill   refine-skill
rollback-skill update-skill   delete-skill    list-skills
get-skill      list-skill-executions         get-skill-execution-output
                    + skills-marketplace/{clone,execute,get,list}
```

**Not a config file. A versioned, executable, shareable artefact with a marketplace and a rollback.**
A skill can be created, refined, rolled back, cloned from someone else, and executed with its output
retrieved.

### 6. Agent wallets

`api-v4/wallets/list-agentcard-wallets`, alongside the x402 endpoints on both their API and
Browserbase's. **Agents with a card, paying for their own sessions.** Early, but both companies have
built it, which is usually the signal.

---

## Part 3: which of these apply to us

**Four of the six are not ours to build, and saying so is the useful part.**

| their system | ours | verdict |
|---|---|---|
| **Thinking levels** | **none — we have no model** | **N/A, and correct.** We refuse to own the control loop. A reasoning dial is an agent feature |
| **Structured output** | `objects` mode, `read` | **Partly.** We return structure; we do not take a schema and validate against it |
| **Human-in-the-loop** | **`browser_ask` + `/ask.png` + `/answer`** | **We have this, and ours is a different shape** |
| **MCP remote HTTP** | **MCP over stdio *and* Streamable HTTP** | **Already have it** |
| **Skills lifecycle** | one `skills/openwebhands/SKILL.md` | **Real gap** |
| **Agent wallets** | nothing | **N/A — we do not charge** |

### HITL is the one where we should be honest about the difference

**Theirs stops the run; ours stops mid-action.**

Their agent ends at a checkpoint, hands over a live view, and a **new run** continues. Ours
interrupts the action in progress, shows **a live crop of the specific thing** — the QR, the code
field — takes the answer back through `/answer`, and **continues the same call.**

**Ours is simpler and theirs is more robust**, and both claims are true:

- **Ours is better for the common case** — one call, one interruption, no run bookkeeping, and the
  person sees only the crop rather than a whole browser they could misuse.
- **Theirs is better for a long human delay.** Fifteen minutes of keep-alive, a real browser the
  person can navigate, and a resumable run id. If the human walks away, their design survives it and
  ours holds a connection open.

**What to take from theirs:** an **explicit `browser.reattached`-style event**, so a client can tell
a resume from a fresh start, and a **keep-alive value the caller sets** rather than a fixed idle
timeout. Both are small.

### And the two things I would actually build

**1. A schema-validated extraction verb.** They take a JSON Schema and return validated JSON *and*
the prose. We have `read` and `objects` but no way for a caller to say "give me these fields". **This
is the closest thing to a gap that is unambiguously ours to close** — it is browser-layer work, it
needs no model, and it is the difference between returning a page and returning an answer.

**2. A skills lifecycle, not a skills file.** They have twelve endpoints and a marketplace. We have
one markdown file that a test enforces stays in sync with the CLI. **Versioning and rollback are the
parts that matter** — a skill that cannot be rolled back is a config file with a nicer name.

**And the one from the other document:** the **hosted DevTools proxy**. Browserbase did not build a
session viewer; they proxied Chrome's own, per tab, behind a short-lived token. We already emit
`/live` and `/events`. That is the highest return on the smallest work in either stack.

---

## The uncomfortable summary

**Their agent systems are not browser features, and we should not copy them.** Thinking levels,
structured output and agent wallets only exist because they own the loop — the thing we deliberately
refuse.

**What is genuinely transferable is smaller and sharper:** the DevTools proxy, a schema-validated
extraction, a skill lifecycle with rollback, and two small HITL improvements. **Everything else on
their list is a reason we are a different product, not a list of things we are missing.**
