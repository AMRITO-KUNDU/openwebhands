/**
 * openwebhands — a browser for agents, from JavaScript.
 *
 *   import { Browser } from "openwebhands";
 *
 *   const browser = new Browser();          // starts the daemon if it is not running
 *   await browser.goto("https://example.com");
 *   console.log(await browser.snapshot());
 *   await browser.act("click the more information link");
 *
 * No dependencies: fetch and node:child_process are enough. No model, no key, no
 * account — the daemon is one binary on your machine.
 */

import { spawn } from "node:child_process";
import { randomBytes } from "node:crypto";

export const DEFAULT_BASE_URL = "http://127.0.0.1:7373";
export const DEFAULT_SESSION = "default";
export const VERSION = "0.43.0";

/** The daemon answered, and the answer was an error. */
export class OpenWebHandsError extends Error {
  constructor(message, status = 0, body = null) {
    super(message);
    this.name = "OpenWebHandsError";
    this.status = status;
    this.body = body;
  }
}

/** Nothing on the page answered the instruction. */
export class NoMatchError extends OpenWebHandsError {
  constructor(message, status = 422, body = null) {
    super(message, status, body);
    this.name = "NoMatchError";
  }
}

/** No daemon was reachable, and none could be started. */
export class ConnectionFailed extends OpenWebHandsError {
  constructor(message) {
    super(message, 0, null);
    this.name = "ConnectionFailed";
  }
}

/**
 * A browser on this machine, driven over HTTP.
 *
 * @param {object} [options]
 * @param {string} [options.baseUrl] where the daemon listens
 * @param {string} [options.session] which session to use; sessions are separate browsers
 * @param {boolean} [options.start] start the daemon when it is not running and `openwebhands` is on PATH
 * @param {number} [options.timeoutMs] how long one call may take
 * @param {string} [options.token] HTTP bearer token, defaults to OPENWEBHANDS_HTTP_TOKEN
 */
export class Browser {
  constructor(options = {}) {
    this.baseUrl = (options.baseUrl ?? DEFAULT_BASE_URL).replace(/\/+$/, "");
    this.session = options.session ?? DEFAULT_SESSION;
    this.timeoutMs = options.timeoutMs ?? 180_000;
    this.shouldStart = options.start ?? true;
    this.token = options.token ?? process.env.OPENWEBHANDS_HTTP_TOKEN ?? "";
    const parsed = new URL(this.baseUrl);
    const local = ["127.0.0.1", "localhost", "[::1]"].includes(parsed.hostname);
    if (this.token && !local && parsed.protocol !== "https:") throw new Error("HTTP bearer tokens require HTTPS for remote daemon URLs");
    this.child = null;
    this.ready = false;
    this.healthBody = null;
  }

  toString() {
    return `Browser(${this.baseUrl}, session: ${this.session})`;
  }

  // ---- lifecycle ---------------------------------------------------------

  async health() {
    if (this.ready) return this.healthBody;
    try {
      this.healthBody = await this.#request("GET", "/health");
      this.ready = true;
      return this.healthBody;
    } catch (error) {
      if (!(error instanceof ConnectionFailed) || !this.shouldStart) throw error;
      await this.#launch();
      this.healthBody = await this.#request("GET", "/health");
      this.ready = true;
      return this.healthBody;
    }
  }

  /** Start the daemon, once, when this client is allowed to and it is local. */
  async #launch() {
    const url = new URL(this.baseUrl);
    if (!["127.0.0.1", "localhost"].includes(url.hostname) || url.protocol !== "http:") {
      throw new ConnectionFailed(
        `no openwebhands daemon at ${this.baseUrl}, and it is not a local address this client could start one on`,
      );
    }
    if (!this.token) this.token = randomBytes(32).toString("hex");
    this.child = spawn("openwebhands", ["serve", "--addr", `${url.hostname}:${url.port || 7373}`], {
      stdio: "ignore",
      detached: true,
      env: { ...process.env, OPENWEBHANDS_HTTP_TOKEN: this.token },
    });
    this.child.on("error", () => {
      this.child = null;
    });
    this.child.unref();

    const deadline = Date.now() + 20_000;
    while (Date.now() < deadline) {
      try {
        await this.#request("GET", "/health");
        return;
      } catch (err) {
        if (!(err instanceof ConnectionFailed)) throw err;
        if (!this.child || this.child.exitCode !== null) throw new ConnectionFailed("openwebhands serve exited before becoming ready");
        await new Promise((resolve) => setTimeout(resolve, 150));
      }
    }
    throw new ConnectionFailed(
      `started \`openwebhands serve\` but it did not answer at ${this.baseUrl} within 20s. Install it from https://github.com/AMRITO-KUNDO/openwebhands#install or run it yourself.`,
    );
  }

  /** Close this session's browser. The daemon keeps running. */
  async close() {
    try {
      await this.#request("POST", "/v1/close", { session: this.session });
    } catch {
      // Closing something already closed is not a failure worth raising.
    }
    this.ready = false;
  }

  /** Stop the daemon this client started, if it started one. */
  shutdown() {
    if (this.child) {
      try {
        process.kill(-this.child.pid);
      } catch {
        this.child.kill();
      }
      this.child = null;
    }
    this.ready = false;
  }

  // ---- navigation --------------------------------------------------------

  /** Navigate and return {url, title, status, status_text}. */
  goto(url, timeoutMs) {
    const payload = { session: this.session, url };
    if (timeoutMs !== undefined) payload.timeout_ms = timeoutMs;
    return this.#request("POST", "/v1/goto", payload);
  }

  /** Run one expression in the page. */
  evaluate(expression) {
    return this.#request("POST", "/v1/evaluate", { session: this.session, expression });
  }

  /** The page's visible text. */
  async text() {
    const body = await this.#request("GET", "/v1/text", null, { session: this.session });
    return body.text;
  }

  // ---- reading -----------------------------------------------------------

  /**
   * The page as a tree, one line per node, each with a bracketed id.
   * The id on a line is what click/fill take.
   */
  async snapshot(options = {}) {
    const body = await this.snapshotDetails(options);
    return body.tree;
  }

  /** The whole snapshot response: {url, title, tree, ids?}. */
  snapshotDetails(options = {}) {
    const query = { session: this.session };
    if (options.format) query.format = options.format;
    if (options.full) query.full = "true";
    if (options.maxDepth !== undefined) query.max_depth = String(options.maxDepth);
    if (options.filter) query.filter = options.filter;
    if (options.compact) query.compact = "true";
    if (options.withIds) query.ids = "1";
    return this.#request("GET", "/v1/snapshot", null, query);
  }

  /**
   * Pull the named fields off the page. A field the page does not show is omitted
   * rather than invented; a page that answers nothing throws NoMatchError.
   */
  async extract(fields, instruction = "") {
    const body = await this.#request("POST", "/v1/extract", {
      session: this.session,
      fields: Array.isArray(fields) ? fields : [...fields],
      instruction,
    });
    return body.data;
  }

  // ---- acting ------------------------------------------------------------

  /** Do what a sentence says. Needs no snapshot and no id. */
  act(instruction) {
    return this.#request("POST", "/v1/run", { session: this.session, instruction });
  }

  click(id) { return this.#action("click", id); }
  fill(id, value) { return this.#action("fill", id, value); }
  type(id, value) { return this.#action("type", id, value); }
  press(id, key) { return this.#action("press", id, key); }
  hover(id) { return this.#action("hover", id); }
  check(id) { return this.#action("check", id); }
  uncheck(id) { return this.#action("uncheck", id); }
  scrollTo(id) { return this.#action("scroll_to", id); }

  select(id, ...values) {
    const payload = { session: this.session, op: "select", id };
    if (values.length === 1) payload.value = values[0];
    else payload.values = values;
    return this.#request("POST", "/v1/run", payload);
  }

  /** Run several actions in one call, in order. */
  run(actions) {
    return this.#request("POST", "/v1/run", { session: this.session, actions });
  }

  /** Run a script against a Playwright-shaped page. Off unless the daemon allows it. */
  code(script) {
    return this.#request("POST", "/v1/run", { session: this.session, code: script });
  }

  #action(op, id, value) {
    const payload = { session: this.session, op, id };
    if (value !== undefined) payload.value = value;
    return this.#request("POST", "/v1/run", payload);
  }

  // ---- capture -----------------------------------------------------------

  /** A PNG of the page, as a Uint8Array. */
  async screenshot(path, options = {}) {
    const query = { session: this.session };
    if (options.fullPage) query.full_page = "true";
    const bytes = await this.#request("GET", "/v1/screenshot", null, query, true);
    if (path) {
      const { writeFile } = await import("node:fs/promises");
      await writeFile(path, bytes);
    }
    return bytes;
  }

  /** The page as a PDF, as a Uint8Array. */
  async pdf(path, options = {}) {
    const query = { session: this.session };
    if (options.format) query.format = options.format;
    const bytes = await this.#request("GET", "/v1/pdf", null, query, true);
    if (path) {
      const { writeFile } = await import("node:fs/promises");
      await writeFile(path, bytes);
    }
    return bytes;
  }

  // ---- transport ---------------------------------------------------------

  async #request(method, path, payload = null, query = null, raw = false) {
    if (path !== "/health" && path !== "/v1/close" && !this.ready && this.shouldStart) await this.health();
    let url = this.baseUrl + path;
    if (query) {
      const search = new URLSearchParams();
      for (const [key, value] of Object.entries(query)) {
        if (value !== undefined && value !== null) search.set(key, String(value));
      }
      const encoded = search.toString();
      if (encoded) url += `?${encoded}`;
    }

    const init = { method, headers: { Accept: "application/json" }, signal: AbortSignal.timeout(this.timeoutMs), redirect: "error" };
    if (this.token) init.headers.Authorization = `Bearer ${this.token}`;
    if (payload !== null) {
      init.headers["Content-Type"] = "application/json";
      init.body = JSON.stringify(payload);
    }

    let response;
    try {
      response = await fetch(url, init);
    } catch (error) {
      throw new ConnectionFailed(`no openwebhands daemon at ${this.baseUrl} (${error.message})`);
    }

    const contentType = response.headers.get("content-type") ?? "";
    if (!response.ok) {
      const text = await response.text();
      let message = text.trim();
      try {
        const decoded = JSON.parse(text);
        if (decoded && typeof decoded === "object" && "error" in decoded) message = String(decoded.error);
      } catch {
        // Not JSON: keep the text, it is the daemon's own wording.
      }
      const ErrorClass = response.status === 422 ? NoMatchError : OpenWebHandsError;
      throw new ErrorClass(message, response.status, text);
    }

    if (raw || !contentType.includes("application/json")) {
      return new Uint8Array(await response.arrayBuffer());
    }
    const text = await response.text();
    return text ? JSON.parse(text) : null;
  }
}

/** Client is the plainer name for the same thing. */
export const Client = Browser;
export default Browser;
