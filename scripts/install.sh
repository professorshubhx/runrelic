#!/bin/sh
set -eu
src=${1:-$(dirname "$0")}
dest=${2:-"$HOME/.local/bin"}
case $(uname -s) in Linux) os=linux;; Darwin) os=darwin;; *) echo "Unsupported OS" >&2; exit 1;; esac
case $(uname -m) in x86_64|amd64) arch=amd64;; arm64|aarch64) arch=arm64;; *) echo "Unsupported architecture" >&2; exit 1;; esac
file=runrelic_0.1.0_${os}_${arch}
expected=$(awk -v f="$file" '$2==f{print $1}' "$src/checksums.txt")
mkdir -p "$dest"
tmp=$(mktemp "$dest/.runrelic.XXXXXX")
trap 'rm -f "$tmp"' EXIT
cp "$src/$file" "$tmp"
if command -v sha256sum >/dev/null; then hash=$(sha256sum "$tmp"); else hash=$(shasum -a 256 "$tmp"); fi
[ "$expected" = "${hash%% *}" ] || { echo 'Checksum mismatch' >&2; exit 1; }
chmod 755 "$tmp"
[ "$("$tmp" --version)" = "runrelic v0.1.0" ] || exit 1
mv -f "$tmp" "$dest/runrelic"
echo "Installed $dest/runrelic. Add $dest to PATH if needed."
