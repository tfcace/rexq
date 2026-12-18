#!/bin/sh
# Builds the archives of a release, and their checksums.
#
#   scripts/package.sh v0.1.0 [DIR]
#
# It writes into DIR (dist unless given):
#
#   rexq-<tag>-darwin-arm64.tar.gz
#   rexq-<tag>-darwin-amd64.tar.gz
#   SHA256SUMS
#
# Each archive holds one folder, named as the archive is, with the binary
# in bin/, the Rex module in lua/, the README and the license. That is the
# layout rexpkg installs: it puts lua/ on Rex's package.path, and the
# module finds the binary beside it. The Release workflow runs this for a
# pushed tag.
set -eu

tag=${1:?usage: scripts/package.sh TAG [DIR]}
out=${2:-dist}

root=$(cd "$(dirname "$0")/.." && pwd)
mkdir -p "$out"
out=$(cd "$out" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# Files in the archive belong to root, not to whoever built it. GNU tar and
# the BSD tar of macOS spell that differently.
if tar --version | grep -q GNU; then
  owner="--owner=0 --group=0 --numeric-owner"
else
  owner="--uid 0 --gid 0 --numeric-owner"
fi

cd "$root"
for arch in arm64 amd64; do
  name=rexq-$tag-darwin-$arch
  mkdir -p "$work/$name/bin" "$work/$name/lua"
  CGO_ENABLED=0 GOOS=darwin GOARCH=$arch \
    go build -trimpath -ldflags "-s -w" -o "$work/$name/bin/rexq" ./cmd/rexq
  cp rex/rexq.lua "$work/$name/lua/rexq.lua"
  cp README.md LICENSE "$work/$name/"
  # COPYFILE_DISABLE keeps the tar of macOS from adding ._ files.
  # shellcheck disable=SC2086
  COPYFILE_DISABLE=1 tar -C "$work" $owner -czf "$out/$name.tar.gz" "$name"
done

cd "$out"
if command -v sha256sum >/dev/null 2>&1; then
  sha256sum "rexq-$tag"-darwin-*.tar.gz > SHA256SUMS
else
  shasum -a 256 "rexq-$tag"-darwin-*.tar.gz > SHA256SUMS
fi
