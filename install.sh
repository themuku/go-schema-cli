#!/bin/sh
set -eu

REPOSITORY="themuku/go-schema-cli"
INSTALL_DIR="/usr/local/bin"
BINARY="go-schema"

fail() {
  printf 'Error: %s\n' "$*" >&2
  exit 1
}

for command in curl tar uname; do
  command -v "$command" >/dev/null 2>&1 || fail "Required command not found: $command"
done

os=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$os" in
  darwin|linux) ;;
  *) fail "Unsupported operating system: $os" ;;
esac

machine=$(uname -m)
case "$machine" in
  x86_64|amd64) arch="amd64" ;;
  arm64|aarch64) arch="arm64" ;;
  *) fail "Unsupported architecture: $machine" ;;
esac

printf 'Detecting latest go-schema-cli release...\n'
if release_json=$(curl --fail --location --silent \
  "https://api.github.com/repos/${REPOSITORY}/releases/latest"); then
  tag=$(printf '%s\n' "$release_json" |
    sed -n 's/.*"tag_name":[[:space:]]*"\([^"]*\)".*/\1/p' |
    head -n 1)
else
  tag=""
fi

archive="go-schema-cli_${os}_${arch}.tar.gz"
if [ -n "$tag" ]; then
  url="https://github.com/${REPOSITORY}/releases/download/${tag}/${archive}"
  printf 'Downloading %s (%s/%s)...\n' "$tag" "$os" "$arch"
else
  url="https://github.com/${REPOSITORY}/releases/latest/download/${archive}"
  printf 'GitHub Releases API unavailable; downloading the latest %s release...\n' "$os"
fi
tmp_dir=$(mktemp -d) || fail "Could not create a temporary directory."
trap 'rm -rf "$tmp_dir"' EXIT HUP INT TERM

curl --fail --location --silent --show-error "$url" -o "$tmp_dir/$archive" ||
  fail "Could not download release asset: $url"
tar -xzf "$tmp_dir/$archive" -C "$tmp_dir" "$BINARY" ||
  fail "Could not extract $BINARY from the release archive."
[ -f "$tmp_dir/$BINARY" ] || fail "The release archive does not contain $BINARY."

if [ -w "$INSTALL_DIR" ]; then
  install -m 0755 "$tmp_dir/$BINARY" "$INSTALL_DIR/$BINARY"
else
  command -v sudo >/dev/null 2>&1 || fail "$INSTALL_DIR is not writable and sudo is not available."
  printf '%s is not writable; requesting sudo to install %s...\n' "$INSTALL_DIR" "$BINARY"
  sudo mkdir -p "$INSTALL_DIR"
  sudo install -m 0755 "$tmp_dir/$BINARY" "$INSTALL_DIR/$BINARY"
fi

printf 'Installed %s to %s/%s\n' "$BINARY" "$INSTALL_DIR" "$BINARY"
