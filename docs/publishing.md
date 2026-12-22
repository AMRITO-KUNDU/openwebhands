# Publishing

The repository is a multi-module Go workspace plus two client packages. This file
is the release checklist, in the order it has to happen.

## Go modules

Two modules:

```
contracts/    github.com/AMRITO-KUNDU/openwebhands/contracts   (no dependencies)
.             github.com/AMRITO-KUNDU/openwebhands             (sdk, plugins, apps)
```

`sdk/`, `plugins/` and `apps/` are packages of the root module, so
`go get github.com/AMRITO-KUNDU/openwebhands/sdk` resolves against one tag.

### Tagging

Both modules are tagged at the same commit, because the root requires contracts
at a real version:

```bash
VERSION=0.43.0
git tag "contracts/v$VERSION"
git tag "v$VERSION"          # the root module, plus binaries, image, notes
git push --tags
```

`contracts` is tagged first: a consumer resolving the root module needs
`contracts/v0.43.0` to exist on the proxy. The `replace` to `./contracts` in the
root `go.mod` is what makes a clean clone build without a proxy, and Go ignores it
for anyone who requires the module rather than working in it.

Pushing a `v*` tag runs `.github/workflows/release.yml`, which builds the binaries
for linux/darwin/windows and publishes the container image. That is irreversible
in the sense that matters: a tag that has been fetched is a version someone can
depend on, so tag from a commit whose CI is green.

## Version numbers

One place carries the version:

- `sdk/client.go` — `var Version = "x.y.z"`, which `openwebhands version` and the
  MCP handshake both report. The Makefile overrides it with `-ldflags` when it
  builds a release binary.

`make version` prints it. Bump it in the release commit, then tag that commit.
