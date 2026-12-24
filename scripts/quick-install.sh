#!/bin/sh
# Download the published v0.1.0 binary. Hashes are pinned to this release.
set -eu
case "$(uname -s):$(uname -m)" in
 Linux:x86_64|Linux:amd64) target=linux_amd64; sha=78b529f2cb8cca81573f26717db5568d8cb5380d36c8119a5c2398e648493cbd ;;
 Linux:aarch64|Linux:arm64) target=linux_arm64; sha=7cb18957527ac08cf5bf9c179dcca8f36bba4ce6695e31516071e39f585f0497 ;;
 Darwin:x86_64) target=darwin_amd64; sha=3b83794ac0ff85b771dee80eee268131b7e7dbc5d0f8692c56cf4b84dde6aded ;;
 Darwin:arm64) target=darwin_arm64; sha=d639c674c4e8435f9298e58d956a28d7af89f916c496e777ece6292041354169 ;;
 *) echo 'Supported platforms: Linux and macOS on AMD64 or ARM64' >&2; exit 1 ;;
esac
dest=${1:-"$HOME/.local/bin"}
mkdir -p "$dest"
[ ! -d "$dest/runrelic" ] || { echo 'Destination is a directory' >&2; exit 1; }
tmp=$(mktemp "$dest/.runrelic.XXXXXX")
trap 'rm -f "$tmp"' EXIT
curl -fsSL --retry 2 "https://github.com/professorshubhx/runrelic/releases/download/v0.1.0/runrelic_0.1.0_$target" -o "$tmp"
if command -v sha256sum >/dev/null; then hash=$(sha256sum "$tmp"); else hash=$(shasum -a 256 "$tmp"); fi
[ "${hash%% *}" = "$sha" ] || { echo 'Checksum mismatch. Installation stopped.' >&2; exit 1; }
chmod 755 "$tmp"
[ "$("$tmp" --version)" = 'runrelic v0.1.0' ] || exit 1
mv -f "$tmp" "$dest/runrelic"
echo "Installed RunRelic v0.1.0 in $dest"
