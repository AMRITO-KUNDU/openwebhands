# Architecture: one native harness, replaceable capabilities

OpenWebHands is not an AI model or a collection of separate browser implementations.
The caller decides what to do. One native browser engine executes the work, and
CLI, HTTP, MCP and SDK entry points adapt their respective wire formats.

```
shell CLI   MCP (3 tools)   HTTP    Go SDK
    │           │            │        │
    └───────────┴────────────┴────────┘
              SDK engine
          EnginePlugins composition
       ┌────────┬─────────┬──────────┐
     driver   perception  actions   visual + reader
       │          │          │         │
       └──────────┴──────────┴─────────┘
                Browser/Tab contracts
              Chromium CDP implementation

             capability registry
    evaluation | frames | emulation | storage
    observation/network | input | diagnostics
```

## The contract

- `contracts/` defines the stable browser, tab, perception, action, visual, content read and
  command capability contracts. It imports neither Chromium nor a transport.
- `sdk/engine_plugins.go` is the composition root. `EnginePlugins` can replace
  browser construction, perception, actions, image capture/comparison, document reading and
  command providers. The default is the compiled native implementation.
- `plugins/browser-cdp/` supplies the browser/tab backend and seven small
  registered command providers. Each provider owns one coherent set of operations
  and uses the same browser and session. No command starts another browser.
- `plugins/mapper-dom/` supplies the perception contract. Structured legacy SDK
  extraction and the native accessibility tree have distinct response formats;
  both are selected through the same injected provider. Agent snapshots never
  silently fall back to guessed positional references.
- `plugins/reader-markdown/` uses the MIT-licensed [html-to-markdown](https://github.com/JohannesKaufmann/html-to-markdown/tree/v2.5.2) converter over the driver’s visible rendered HTML. It never filters the actionable AX view and never launches or fetches independently. Text, Markdown, main scope and URL metadata are shared across CLI, HTTP, MCP and SDK.
- `plugins/visual/` owns capture and the pixel comparison algorithm. Conditional
  screenshot history belongs to the transport session; the algorithm does not.
- `plugins/actions-native/` is the single action provider. `sdk/bound_action.go` adapts a strict bound target to it. MCP and HTTP
  resolve their wire references, then call the same implementation; no second
  click, fill, select or checkbox algorithm exists in a transport.

The shipped executable is statically linked. The plugin design uses typed Go
interfaces and a compiled registry, not arbitrary native shared objects, Node
workers or an untrusted runtime installer. A replacement is explicit; it does
not require editing every command or retaining a separate browser state.

## Swap a component

```go
plugins := openwebhands.DefaultEnginePlugins()
plugins.Perception = myPerceptionProvider // implements contracts.PerceptionPlugin
plugins.Reader = myDocumentReader // implements contracts.ContentReader
plugins.Commands = []contracts.CommandPlugin{myStorageProvider}
browser, err := openwebhands.LaunchLocalBrowserWithPlugins(ctx, options, plugins)
```

A command provider declares its name, supported command names, whether a command
requires code mode, and a typed execution function. Replacing a named provider
must preserve its operation set and code-policy declarations. Colliding names
are errors. The registry checks policy before dispatch, including replacements.
`TestPluginReplacement` and `TestEnginePluginComposition` exercise replacement and
policy preservation without a browser.

`openwebhands plugin list` and `plugin show <name>` display the compiled providers.
The binary does **not** install or execute packages fetched from arbitrary URLs.
Custom builds can register providers; public runtime third-party loading is
not implemented.

## Rules for new capabilities

1. Define the capability and its inputs in the contracts layer, not in CLI output.
2. Implement it in one provider and register it in the composition root.
3. Reuse the native driver or existing provider. Don't duplicate browser state,
   selector resolution, visibility or input logic.
4. Add thin adapters in only the interfaces that need the operation. MCP remains
   three tools, not a separate tool per CLI verb. Preserve existing SDK shapes.
5. Add a unit test for the provider contract and a real browser regression
   through the user's entry point. Unsupported operations fail explicitly.
6. Document limitations, security policy, and any new dependency or binary-size
   cost. Do not claim parity from a successful build or a command's existence.

The current migration retains legacy structured extraction APIs and the existing
MCP/SDK wire contract. A full public provider ecosystem, hosted browser providers,
runtime third-party plugins, and remaining upstream agent-browser features are
separate work; they are not silently emulated.


## Reuse policy

Depend on proven, compatible, pinned projects where an isolated contract can
wrap them. We do not start a second browser, duplicate state or copy a whole
rival CLI simply to reuse a small capability. Evaluate licenses, actual linked
binary size, maintenance, live correctness and the transitive dependency graph.
See [the reuse inventory](reuse.md). The AX compiler/reference binding and
browser-state semantics remain project-specific because an article extractor
or generic HTML conversion library cannot preserve the live node identity or
strict action policy.
