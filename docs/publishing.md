# Publishing

The repository is a multi-module Go workspace plus two client packages. This file
is the release checklist, in the order it has to happen.

## Go modules

Each directory with a `go.mod` is its own module:

```
contracts/              github.com/AMRITO-KUNDU/openwebhands/contracts
sdk/                    github.com/AMRITO-KUNDU/openwebhands/sdk
plugins/browser-cdp     github.com/AMRITO-KUNDU/openwebhands/plugins/browser-cdp
plugins/mapper-dom      github.com/AMRITO-KUNDU/openwebhands/plugins/mapper-dom
plugins/protocol-http   github.com/AMRITO-KUNDU/openwebhands/plugins/protocol-http
plugins/protocol-mcp    github.com/AMRITO-KUNDU/openwebhands/plugins/protocol-mcp
apps/cli                github.com/AMRITO-KUNDU/openwebhands/apps/cli
apps/demo               github.com/AMRITO-KUNDU/openwebhands/apps/demo
apps/bench              github.com/AMRITO-KUNDU/openwebhands/apps/bench
```

### Why `replace` is still there, and what has to change to publish

Every module currently requires its siblings at `v0.0.0` and points at them with a
`replace` to a relative path. That is what makes the workspace build from a clean
clone with no network, and it is what `go.work` is for. It is also why
`go get github.com/AMRITO-KUNDU/openwebhands/sdk` does not resolve yet: a
relative `replace` is not honoured for a downstream consumer.

The moment the modules are to be consumed by `go get`, two things change:

1. The `require` lines take real versions (`sdk v0.43.0`, not `v0.0.0`).
2. The `replace` lines are removed from the published `go.mod` files.

Local development keeps working either way, because `go.work` overrides both.

### Tagging

Go resolves a module in a subdirectory by a prefixed tag, so every module needs
its own tag at the same commit:

```bash
VERSION=0.43.0
for m in contracts sdk plugins/browser-cdp plugins/mapper-dom \
         plugins/protocol-http plugins/protocol-mcp apps/cli apps/demo apps/bench; do
  git tag "$m/v$VERSION"
done
git tag "v$VERSION"          # the repository release: binaries, image, notes
git push --tags
```

Pushing a `v*` tag runs `.github/workflows/release.yml`, which builds the binaries
for linux/darwin/windows and publishes the container image. That is irreversible
in the sense that matters: a tag that has been fetched is a version someone can
depend on, so tag from a commit whose CI is green.

## Python

```bash
cd sdks/python
python -m build
python -m twine upload dist/*
```

`pyproject.toml` declares no dependencies, which is the property to keep: a client
that needs a package tree to say hello is not easy to integrate.

## JavaScript

```bash
cd sdks/typescript
npm publish --access public
```

`files` is limited to `index.js`, `index.d.ts` and `README.md`, and `dependencies`
is empty. There is no build step — the published file is the source.

## Version numbers

Three places carry the version and must agree:

- `sdk/client.go` — `var Version = "x.y.z"`, which `/version`, `openwebhands
  version` and the MCP handshake all report.
- `sdks/python/pyproject.toml`
- `sdks/typescript/package.json`

`make version` prints the Go one. Bump all three in the release commit, then tag
that commit.

## License and release integrity

Keep the SDK-local `LICENSE` and `NOTICE` copies identical to the repository
root before publishing. Binary releases and the container include both files.
The installers refuse missing, malformed, or mismatched platform checksums.
A checksum proves file integrity against release metadata; it is not an
independent signature or attestation of the executable.
