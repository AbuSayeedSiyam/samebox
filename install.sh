#!/bin/sh
# Samebox installer (macOS / Linux). Downloads the latest release for the
# current platform, verifies the checksum, and installs to ~/.local/bin
# (or /usr/local/bin if writable and preferred). No piping to shell mid-run:
# this script only downloads a tarball and checksums.
set -eu

REPO="AbuSayeedSiyam/samebox"
command -v curl >/dev/null || { echo "error: curl is required" >&2; exit 1; }
command -v tar >/dev/null || { echo "error: tar is required" >&2; exit 1; }

OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
case "$ARCH" in
  x86_64|amd64) ARCH=amd64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *) echo "error: unsupported architecture: $ARCH" >&2; exit 1 ;;
esac
case "$OS" in
  linux|darwin) ;;
  *) echo "error: unsupported OS: $OS (use the GitHub releases page for Windows)" >&2; exit 1 ;;
esac

echo ">> Fetching latest release tag..."
TAG=$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest" | grep '"tag_name":' | head -1 | sed -E 's/.*"([^"]+)".*/\1/')
[ -n "$TAG" ] || { echo "error: could not determine latest release" >&2; exit 1; }
VERSION=${TAG#v}

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
URL="https://github.com/$REPO/releases/download/$TAG/samebox-$OS-$ARCH.tar.gz"

echo ">> Downloading $URL"
curl -fSL -o "$TMP/samebox.tar.gz" "$URL"
curl -fSL -o "$TMP/checksums.txt" "https://github.com/$REPO/releases/download/$TAG/checksums.txt"

# Linux has sha256sum; stock macOS only has shasum. Pick whichever exists.
SHA_CMD=""
if command -v sha256sum >/dev/null; then
  SHA_CMD="sha256sum"
elif command -v shasum >/dev/null; then
  SHA_CMD="shasum -a 256"
else
  echo "error: need sha256sum or shasum to verify checksums" >&2; exit 1
fi

echo ">> Verifying checksum"
(cd "$TMP" && grep "samebox-$OS-$ARCH.tar.gz" checksums.txt | $SHA_CMD -c -) || {
  echo "error: checksum verification failed" >&2; exit 1; }

tar -xzf "$TMP/samebox.tar.gz" -C "$TMP"

BIN_DIR="$HOME/.local/bin"
mkdir -p "$BIN_DIR"
mv "$TMP/samebox" "$BIN_DIR/samebox"
chmod +x "$BIN_DIR/samebox"

case ":$PATH:" in
  *":$BIN_DIR:"*) ;;
  *) echo ">> NOTE: $BIN_DIR is not on your PATH. Add it:  export PATH=\"\$HOME/.local/bin:\"\$PATH\"" ;;
esac

echo ">> Installed samebox $VERSION to $BIN_DIR/samebox"
"$BIN_DIR/samebox" version
