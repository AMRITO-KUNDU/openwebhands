#!/bin/sh
# openwebhands installer — one command, no toolchain.
#
#   curl -fsSL https://raw.githubusercontent.com/AMRITO-KUNDU/openwebhands/main/install.sh | sh
#
# Downloads the prebuilt binary for this platform from the latest release. It does
# not install Go, clone the repository, or build anything: a stranger's first
# command should not require a compiler, and the previous version of this script
# asked for one (it fetched a Go toolchain and built from source), which is a
# barrier most people close the tab on.
#
# Env:
#   OPENWEBHANDS_VERSION   a tag like v0.1.0. Default: the latest release.
#   OPENWEBHANDS_BIN_DIR   where to put it. Default: ~/.local/bin, or /usr/local/bin
#                          when that is not writable and sudo is available.
#   GITHUB_TOKEN           required while the repository is private, so the release
#                          asset can be fetched. Not needed once it is public.
set -eu

REPO="AMRITO-KUNDU/openwebhands"
VERSION="${OPENWEBHANDS_VERSION:-}"

say()  { printf '%s\n' "$*"; }
die()  { printf 'error: %s\n' "$*" >&2; exit 1; }

# ---- what are we on ---------------------------------------------------------
os=$(uname -s)
case "$os" in
  Linux)  goos=linux ;;
  Darwin) goos=darwin ;;
  MINGW*|MSYS*|CYGWIN*) goos=windows ;;
  *) die "unsupported system: $os. Build from source instead: go build ./apps/cli" ;;
esac

arch=$(uname -m)
case "$arch" in
  x86_64|amd64) goarch=amd64 ;;
  arm64|aarch64) goarch=arm64 ;;
  *) die "unsupported architecture: $arch" ;;
esac

# Windows ARM64 is not published yet; native Linux/macOS ARM64 is available.
[ "$goos/$goarch" != "windows/arm64" ] || die "Windows ARM64 release binary is not published; build from source instead"
asset="openwebhands-${goos}-${goarch}"
[ "$goos" = windows ] && asset="${asset}.exe"

say "openwebhands — ${goos}/${goarch}"

# ---- auth, while the repository is private ----------------------------------
auth=""
if [ -n "${GITHUB_TOKEN:-}" ]; then
  auth="Authorization: Bearer ${GITHUB_TOKEN}"
fi

api="https://api.github.com/repos/${REPO}/releases"
if [ -n "$VERSION" ]; then
  api="${api}/tags/${VERSION}"
else
  api="${api}/latest"
fi

if command -v curl >/dev/null 2>&1; then
  fetch() { if [ -n "$auth" ]; then curl -fsSL -H "$auth" "$1"; else curl -fsSL "$1"; fi; }
  fetch_to() { if [ -n "$auth" ]; then curl -fsSL -H "$auth" -o "$2" "$1"; else curl -fsSL -o "$2" "$1"; fi; }
elif command -v wget >/dev/null 2>&1; then
  fetch() { if [ -n "$auth" ]; then wget -qO- --header="$auth" "$1"; else wget -qO- "$1"; fi; }
  fetch_to() { if [ -n "$auth" ]; then wget -qO "$2" --header="$auth" "$1"; else wget -qO "$2" "$1"; fi; }
else
  die "neither curl nor wget is available"
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

say "resolving release..."
meta=$(fetch "$api") || die "no release found. If the repository is private, set GITHUB_TOKEN."
tag=$(printf '%s' "$meta" | tr ',' '\n' | sed -n 's/.*"tag_name" *: *"\([^"]*\)".*/\1/p' | head -1)
[ -n "$tag" ] || die "could not read a tag from the release metadata"
say "  ${tag}"

base="https://github.com/${REPO}/releases/download/${tag}"

say "downloading ${asset}..."
if ! fetch_to "${base}/${asset}" "${tmp}/${asset}"; then
  cat >&2 <<EOF
error: could not download ${asset} for ${goos}/${goarch}

The release exists (${tag}) but its assets are not publicly downloadable, which is
what a private repository looks like from the outside. Two ways forward:

  # with the GitHub CLI, which knows how to authenticate
  gh release download ${tag} --pattern "${asset}" --dir .

  # or build it, which needs only Go and Chrome
  git clone https://github.com/${REPO}.git && cd openwebhands
  go build -o openwebhands ./apps/cli
EOF
  exit 1
fi

# ---- verify (mandatory; no unverified executable is installed) --------------
sumfile="checksums-${goos}-${goarch}.txt"
fetch_to "${base}/${sumfile}" "${tmp}/${sumfile}" || die "could not download required checksum ${sumfile}"
# Require exactly one valid SHA-256 entry for the exact platform asset name.
want=$(awk -v name="$asset" '($2 == name || $2 == "*" name) { if (length($1) != 64 || $1 ~ /[^0-9a-fA-F]/) exit 1; print tolower($1); n++ } END { if (n != 1) exit 1 }' "${tmp}/${sumfile}") || die "missing, malformed, or duplicate checksum for ${asset}"
if command -v sha256sum >/dev/null 2>&1; then
  got=$(sha256sum "${tmp}/${asset}") || die "SHA-256 calculation failed"
elif command -v shasum >/dev/null 2>&1; then
  got=$(shasum -a 256 "${tmp}/${asset}") || die "SHA-256 calculation failed"
else
  die "SHA-256 verification requires sha256sum or shasum"
fi
got=$(printf '%s\n' "$got" | awk '{print tolower($1)}')
[ "$got" = "$want" ] || die "checksum mismatch for ${asset}"
say "  checksum ok"

# ---- install ----------------------------------------------------------------
dir="${OPENWEBHANDS_BIN_DIR:-}"
if [ -z "$dir" ]; then
  if [ -w "${HOME}/.local/bin" ] || mkdir -p "${HOME}/.local/bin" 2>/dev/null; then
    dir="${HOME}/.local/bin"
  elif [ -w /usr/local/bin ]; then
    dir=/usr/local/bin
  elif command -v sudo >/dev/null 2>&1; then
    dir=/usr/local/bin
  else
    die "no writable bin directory — set OPENWEBHANDS_BIN_DIR"
  fi
fi
mkdir -p "$dir"

dest="${dir}/openwebhands"
[ "$goos" = windows ] && dest="${dest}.exe"

if [ -w "$dir" ]; then
  cp "${tmp}/${asset}" "$dest"
else
  say "installing to ${dir} (needs sudo)"
  sudo cp "${tmp}/${asset}" "$dest"
fi
chmod +x "$dest" 2>/dev/null || true

say ""
say "installed ${tag} to ${dest}"

case ":${PATH}:" in
  *":${dir}:"*) ;;
  *) say ""
     say "note: ${dir} is not on your PATH. Add it:"
     say "  export PATH=\"${dir}:\$PATH\"" ;;
esac

say ""
say "next:"
say "  openwebhands init      write a starter config.yaml"
say "  openwebhands doctor    check the browser and the tools on this machine"
say "  openwebhands agent open https://example.com   open and observe"
say "  openwebhands agent     serve agent-mode MCP over stdio"
say ""
say "openwebhands needs Chrome or Chromium on the machine. That is the whole dependency list."
