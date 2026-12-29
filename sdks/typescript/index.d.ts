/** Types for the openwebhands JavaScript client. */

export declare const DEFAULT_BASE_URL: string;
export declare const DEFAULT_SESSION: string;
export declare const VERSION: string;

export interface BrowserOptions {
  /** Where the daemon listens. Defaults to http://127.0.0.1:7373 */
  baseUrl?: string;
  /** Which session to use. Sessions are separate browsers. Defaults to "default". */
  session?: string;
  /** Start the daemon when it is not running and `openwebhands` is on PATH. */
  start?: boolean;
  /** How long one call may take, in milliseconds. */
  timeoutMs?: number;
  /** HTTP bearer token for an existing daemon; defaults to OPENWEBHANDS_HTTP_TOKEN. */
  token?: string;
}

export interface HealthResponse {
  status: string;
  product: string;
  version: string;
  sessions: number;
}

export interface GotoResponse {
  url: string;
  title: string;
  status?: number;
  status_text?: string;
}

export interface SnapshotOptions {
  format?: "tree" | "cli" | "markdown";
  full?: boolean;
  maxDepth?: number;
  filter?: string;
  compact?: boolean;
  withIds?: boolean;
}

export interface SnapshotResponse {
  url: string;
  title: string;
  tree: string;
  ids?: Record<string, string>;
}

export interface RunResponse {
  completed?: number;
  url?: string;
  action_description?: string;
  message?: string;
}

export interface RunAction {
  op: "click" | "fill" | "type" | "select" | "press" | "hover" | "check" | "uncheck" | "scroll_to";
  id: string;
  value?: string;
  values?: string[] | string;
}

export declare class OpenWebHandsError extends Error {
  readonly status: number;
  readonly body: unknown;
  constructor(message: string, status?: number, body?: unknown);
}

export declare class NoMatchError extends OpenWebHandsError {}

export declare class ConnectionFailed extends OpenWebHandsError {}

export declare class Browser {
  constructor(options?: BrowserOptions);
  readonly baseUrl: string;
  readonly session: string;
  health(): Promise<HealthResponse>;
  close(): Promise<void>;
  shutdown(): void;

  goto(url: string, timeoutMs?: number): Promise<GotoResponse>;
  evaluate<T = unknown>(expression: string): Promise<T>;
  text(): Promise<string>;

  snapshot(options?: SnapshotOptions): Promise<string>;
  snapshotDetails(options?: SnapshotOptions): Promise<SnapshotResponse>;
  extract(fields: string[] | Iterable<string>, instruction?: string): Promise<Record<string, string>>;

  act(instruction: string): Promise<RunResponse>;
  click(id: string): Promise<RunResponse>;
  fill(id: string, value: string): Promise<RunResponse>;
  type(id: string, value: string): Promise<RunResponse>;
  press(id: string, key: string): Promise<RunResponse>;
  hover(id: string): Promise<RunResponse>;
  check(id: string): Promise<RunResponse>;
  uncheck(id: string): Promise<RunResponse>;
  scrollTo(id: string): Promise<RunResponse>;
  select(id: string, ...values: string[]): Promise<RunResponse>;
  run(actions: RunAction[]): Promise<RunResponse>;
  code(script: string): Promise<unknown>;

  screenshot(path?: string, options?: { fullPage?: boolean }): Promise<Uint8Array>;
  pdf(path?: string, options?: { format?: string }): Promise<Uint8Array>;
}

export declare const Client: typeof Browser;
export default Browser;
